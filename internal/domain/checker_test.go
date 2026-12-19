package domain

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeNet replaces every network seam for one test. Fields left nil behave
// like an unregistered domain (no DNS records, WHOIS error, no TLS).
type fakeNet struct {
	ns    bool
	ip    bool
	mx    bool
	tls   bool
	whois func(domain string, servers ...string) (string, error)
	rdap  http.HandlerFunc // nil: no RDAP server for the TLD
}

func (f fakeNet) install(t *testing.T) {
	t.Helper()
	old := struct {
		ns     func(string) ([]*net.NS, error)
		ip     func(string) ([]net.IP, error)
		mx     func(string) ([]*net.MX, error)
		who    func(string, ...string) (string, error)
		tlsFn  func(string) bool
		sl     func(time.Duration)
		client *http.Client
		boot   string
		now    func() time.Time
	}{lookupNS, lookupIP, lookupMX, whoisQuery, hasTLSCert, sleep, rdapHTTPClient, rdapBootstrapURL, now}
	t.Cleanup(func() {
		lookupNS, lookupIP, lookupMX, whoisQuery, hasTLSCert, sleep, now = old.ns, old.ip, old.mx, old.who, old.tlsFn, old.sl, old.now
		rdapHTTPClient, rdapBootstrapURL = old.client, old.boot
		resetRDAP()
	})

	notFound := errors.New("no such host")
	lookupNS = func(string) ([]*net.NS, error) {
		if f.ns {
			return []*net.NS{{Host: "ns1.example."}}, nil
		}
		return nil, notFound
	}
	lookupIP = func(string) ([]net.IP, error) {
		if f.ip {
			return []net.IP{net.IPv4(192, 0, 2, 1)}, nil
		}
		return nil, notFound
	}
	lookupMX = func(string) ([]*net.MX, error) {
		if f.mx {
			return []*net.MX{{Host: "mx.example."}}, nil
		}
		return nil, notFound
	}
	whoisQuery = f.whois
	if whoisQuery == nil {
		whoisQuery = func(string, ...string) (string, error) { return "", errors.New("timeout") }
	}
	hasTLSCert = func(string) bool { return f.tls }
	sleep = func(time.Duration) {}

	resetRDAP()
	if f.rdap == nil {
		rdapBootstrapURL = "http://127.0.0.1:0/unreachable"
		rdapServersOnce.Do(func() { rdapServers = map[string]string{} })
		return
	}
	srv := httptest.NewServer(f.rdap)
	t.Cleanup(srv.Close)
	rdapHTTPClient = srv.Client()
	rdapServersOnce.Do(func() { rdapServers = map[string]string{"test": srv.URL + "/", "com": srv.URL + "/"} })
}

func resetRDAP() {
	rdapServersOnce = sync.Once{}
	rdapServers = nil
	rdapSlots = map[string]chan struct{}{}
	rdapBlocked = map[string]time.Time{}
}

func rdapStatusHandler(code int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(code) }
}

func TestCheckRDAP(t *testing.T) {
	tests := []struct {
		name      string
		code      int
		available bool
		sigs      string
	}{
		{"registered", http.StatusOK, false, "RDAP"},
		{"free", http.StatusNotFound, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeNet{rdap: rdapStatusHandler(tt.code)}.install(t)
			avail, sigs, err := Check("qzxv.test")
			if err != nil || avail != tt.available || strings.Join(sigs, ",") != tt.sigs {
				t.Fatalf("got %v %v %v", avail, sigs, err)
			}
		})
	}
}

func TestCheckReservedRuleSkipsNetwork(t *testing.T) {
	fakeNet{rdap: func(http.ResponseWriter, *http.Request) { t.Error("RDAP must not be queried") }}.install(t)
	avail, sigs, _ := Check("google.test")
	if avail || strings.Join(sigs, ",") != "RESERVED_RULE" {
		t.Fatalf("got %v %v", avail, sigs)
	}
}

func TestCheckRDAPRetriesThenFallsBack(t *testing.T) {
	var calls int
	var mu sync.Mutex
	fakeNet{
		ns: true,
		rdap: func(w http.ResponseWriter, _ *http.Request) {
			mu.Lock()
			calls++
			mu.Unlock()
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusServiceUnavailable)
		},
	}.install(t)
	avail, sigs, _ := Check("qzxv.test")
	if calls != rdapMaxAttempts {
		t.Fatalf("RDAP calls = %d, want %d", calls, rdapMaxAttempts)
	}
	if avail || !strings.Contains(strings.Join(sigs, ","), "DNS_NS") {
		t.Fatalf("fallback result = %v %v", avail, sigs)
	}
}

func TestCheckRDAPUnexpectedStatusFallsBack(t *testing.T) {
	fakeNet{
		whois: func(string, ...string) (string, error) { return "Status: free", nil },
		rdap:  rdapStatusHandler(http.StatusBadRequest),
	}.install(t)
	avail, _, err := Check("qzxv.test")
	if err != nil || !avail {
		t.Fatalf("got %v %v", avail, err)
	}
}

func TestCheckFallback(t *testing.T) {
	registered := func(string, ...string) (string, error) {
		return "Domain Name: X\nRegistrar: Example Registrar\nCreation Date: 2001-01-01", nil
	}
	tests := []struct {
		name      string
		net       fakeNet
		available bool
		sigs      string
	}{
		{"dns records", fakeNet{ns: true, ip: true, mx: true, whois: registered}, false, "DNS_NS,DNS_A,DNS_MX,WHOIS"},
		{"whois registered", fakeNet{whois: registered}, false, "WHOIS"},
		{"whois reserved", fakeNet{whois: func(string, ...string) (string, error) { return "status: reserved", nil }}, false, "RESERVED"},
		{"tls only", fakeNet{tls: true}, false, "SSL"},
		{"whois free", fakeNet{whois: func(string, ...string) (string, error) { return "No match for domain", nil }}, true, ""},

		{"unclear answer", fakeNet{whois: func(string, ...string) (string, error) { return "hello", nil }}, false, ""},

		// "holder:" is only an unavailable indicator, so the signature pass
		// finds nothing and the availability pass must reject it.
		{"unavailable indicator", fakeNet{whois: func(string, ...string) (string, error) {
			return "holder: someone", nil
		}}, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.net.install(t)
			avail, sigs, err := Check("qzxv.test")
			if err != nil || avail != tt.available || strings.Join(sigs, ",") != tt.sigs {
				t.Fatalf("got available=%v sigs=%v err=%v", avail, sigs, err)
			}
		})
	}
}

func TestRDAPBootstrap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dns.json" {
			_, _ = w.Write([]byte(`{"services":[[["foo","bar"],["http://rdap.example/foo","https://rdap.example/foo"]],[["li"],["https://override.example/"]],[[],[]]]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	oldURL, oldClient := rdapBootstrapURL, rdapHTTPClient
	defer func() { rdapBootstrapURL, rdapHTTPClient = oldURL, oldClient; resetRDAP() }()
	rdapBootstrapURL, rdapHTTPClient = srv.URL+"/dns.json", srv.Client()
	resetRDAP()

	tests := map[string]string{
		"x.foo": "https://rdap.example/foo/", // https preferred, slash added
		"x.BAR": "https://rdap.example/foo/",
		"x.li":  "https://override.example/", // bootstrap wins over fallback
		"x.de":  rdapFallbackServers["de"],   // fallback when missing
	}
	for d, want := range tests {
		if got, ok := rdapServerFor(d); !ok || got != want {
			t.Errorf("rdapServerFor(%s) = %q %v, want %q", d, got, ok, want)
		}
	}
	if _, ok := rdapServerFor("x.unknowntld"); ok {
		t.Error("unknown TLD should have no server")
	}
}

func TestRDAPBootstrapFailureUsesFallback(t *testing.T) {
	for _, handler := range []http.HandlerFunc{
		rdapStatusHandler(http.StatusInternalServerError),
		func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not json")) },
	} {
		srv := httptest.NewServer(handler)
		oldURL, oldClient := rdapBootstrapURL, rdapHTTPClient
		rdapBootstrapURL, rdapHTTPClient = srv.URL, srv.Client()
		resetRDAP()
		if got, ok := rdapServerFor("x.li"); !ok || got != rdapFallbackServers["li"] {
			t.Errorf("fallback = %q %v", got, ok)
		}
		srv.Close()
		rdapBootstrapURL, rdapHTTPClient = oldURL, oldClient
	}
	resetRDAP()
}

func TestRDAPNetworkErrorReturnsUnknown(t *testing.T) {
	fakeNet{rdap: rdapStatusHandler(http.StatusOK)}.install(t)
	rdapServers["test"] = "http://127.0.0.1:1/" // nothing listens here
	if got, _ := rdapLookup("x.test"); got != rdapUnknown {
		t.Fatalf("got %v", got)
	}
}

func TestRDAPPerServerLimit(t *testing.T) {
	var mu sync.Mutex
	var active, peak int
	fakeNet{rdap: func(w http.ResponseWriter, _ *http.Request) {
		mu.Lock()
		active++
		if active > peak {
			peak = active
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		mu.Lock()
		active--
		mu.Unlock()
		w.WriteHeader(http.StatusNotFound)
	}}.install(t)

	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); rdapLookup("x.test") }()
	}
	wg.Wait()
	if peak > rdapPerServer {
		t.Fatalf("peak concurrency %d exceeds %d", peak, rdapPerServer)
	}
}

func TestRetryAfter(t *testing.T) {
	tests := []struct {
		header  string
		attempt int
		want    time.Duration
	}{
		{"3", 1, 3 * time.Second},
		{"600", 1, rdapMaxBackoff},
		{"", 1, 2 * time.Second},
		{"bogus", 2, 4 * time.Second},
		{"", 5, rdapMaxBackoff},
	}
	for _, tt := range tests {
		if got := retryAfter(tt.header, tt.attempt); got != tt.want {
			t.Errorf("retryAfter(%q, %d) = %v, want %v", tt.header, tt.attempt, got, tt.want)
		}
	}
}

func TestWHOISIndicators(t *testing.T) {
	if !isAvailableFromWHOIS("%error:101: no entries found") || !isAvailableFromWHOIS("ready for registration") {
		t.Error("available indicators")
	}
	if isAvailableFromWHOIS("registrar: x") {
		t.Error("registered text must not look available")
	}
	if !isUnavailableFromWHOIS("Nserver: ns1") || !isUnavailableFromWHOIS("holder: someone") {
		t.Error("unavailable indicators")
	}
	if isUnavailableFromWHOIS("no match") {
		t.Error("free text must not look registered")
	}
	if !isServiceError("too many requests") || isServiceError("no match") {
		t.Error("service error detection")
	}
}

func TestCheckFallbackErrors(t *testing.T) {
	tests := []struct {
		name string
		net  fakeNet
		want error
	}{
		{"registry refused", fakeNet{whois: func(string, ...string) (string, error) {
			return "Requests of this client are not permitted", nil
		}}, ErrRegistryRefused},
		{"no answer at all", fakeNet{}, ErrNoAnswer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.net.install(t)
			avail, _, err := Check("qzxv.test")
			if avail || !errors.Is(err, tt.want) {
				t.Fatalf("got available=%v err=%v, want %v", avail, err, tt.want)
			}
		})
	}
}
