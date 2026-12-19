package domain

import (
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

func TestLookupRDAP(t *testing.T) {
	tests := []struct {
		name      string
		code      int
		available bool
		err       error
	}{
		{"registered", http.StatusOK, false, nil},
		{"free", http.StatusNotFound, true, nil},
		{"server error", http.StatusBadGateway, false, ErrNoAnswer},
		{"forbidden", http.StatusForbidden, false, ErrRateLimited},
		{"bad request", http.StatusBadRequest, false, ErrNoAnswer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeNet{rdap: rdapStatusHandler(tt.code)}.install(t)
			avail, _, err := LookupRDAP("qzxv.test")
			if avail != tt.available || !errors.Is(err, tt.err) {
				t.Fatalf("got %v %v, want %v %v", avail, err, tt.available, tt.err)
			}
		})
	}
}

func TestLookupRDAPNoServer(t *testing.T) {
	fakeNet{}.install(t) // no RDAP servers at all
	if _, _, err := LookupRDAP("qzxv.test"); !errors.Is(err, ErrNoRDAP) {
		t.Fatalf("err = %v, want ErrNoRDAP", err)
	}
}

func TestRDAPShortRateLimitRetriesThenGivesUp(t *testing.T) {
	var calls atomic.Int32
	fakeNet{rdap: func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "2")
		w.WriteHeader(http.StatusTooManyRequests)
	}}.install(t)
	if _, _, err := LookupRDAP("qzxv.test"); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("err = %v, want ErrRateLimited", err)
	}
	if calls.Load() != rdapMaxAttempts {
		t.Fatalf("calls = %d, want %d", calls.Load(), rdapMaxAttempts)
	}
}

// A long Retry-After blocks the server: later lookups fail at once without
// a request until the pause is over.
func TestRDAPLongRetryAfterBlocksServer(t *testing.T) {
	var calls atomic.Int32
	limited := atomic.Bool{}
	limited.Store(true)
	fakeNet{rdap: func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		if limited.Load() {
			w.Header().Set("Retry-After", "3600")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}}.install(t)
	clock := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	now = func() time.Time { return clock }

	for i := 0; i < 3; i++ {
		if _, _, err := LookupRDAP("qzxv.test"); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("lookup %d: err = %v, want ErrRateLimited", i, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("calls while blocked = %d, want 1", calls.Load())
	}

	clock = clock.Add(time.Hour)
	limited.Store(false)
	if avail, _, err := LookupRDAP("qzxv.test"); err != nil || !avail {
		t.Fatalf("after the pause: %v %v", avail, err)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
}

// A 403 means the address is over its quota: the server is blocked for
// rdapForbiddenPause instead of being asked for every name.
func TestRDAPForbiddenBlocksServer(t *testing.T) {
	var calls atomic.Int32
	fakeNet{rdap: func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}}.install(t)
	clock := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	now = func() time.Time { return clock }

	for i := 0; i < 3; i++ {
		if _, _, err := LookupRDAP("qzxv.test"); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("lookup %d: err = %v, want ErrRateLimited", i, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("calls while blocked = %d, want 1", calls.Load())
	}
	clock = clock.Add(rdapForbiddenPause)
	_, _, _ = LookupRDAP("qzxv.test")
	if calls.Load() != 2 {
		t.Fatalf("calls after the pause = %d, want 2", calls.Load())
	}
}

// Check still falls back to DNS/WHOIS when RDAP is rate limited.
func TestCheckFallsBackWhenRDAPBlocked(t *testing.T) {
	fakeNet{ns: true, rdap: func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(http.StatusTooManyRequests)
	}}.install(t)
	avail, sigs, err := Check("qzxv.test")
	if err != nil || avail || len(sigs) == 0 || sigs[0] != "DNS_NS" {
		t.Fatalf("got %v %v %v", avail, sigs, err)
	}
}

func TestRDAPHost(t *testing.T) {
	resetRDAP()
	t.Cleanup(resetRDAP)
	rdapServersOnce.Do(func() {})
	rdapServers = map[string]string{
		"xyz": "https://rdap.CentralNic.com/xyz/",
		"fm":  "https://rdap.centralnic.com/fm/",
		"odd": "not a url",
	}
	for domain, want := range map[string]string{"a.xyz": "rdap.centralnic.com", "a.fm": "rdap.centralnic.com", "a.odd": "not a url"} {
		if got, ok := RDAPHost(domain); !ok || got != want {
			t.Errorf("RDAPHost(%s) = %q, %v", domain, got, ok)
		}
	}
	if _, ok := RDAPHost("a.none"); ok {
		t.Error("want no host for an unknown TLD")
	}
}
