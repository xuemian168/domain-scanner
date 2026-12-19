package domain

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// rdapStatus is the registry's answer for a domain.
type rdapStatus int

const (
	rdapUnknown    rdapStatus = iota // no RDAP server, server error or network error
	rdapRegistered                   // HTTP 200
	rdapFree                         // HTTP 404
	rdapLimited                      // HTTP 429 after retries, HTTP 403, or the server asked us to stay away
)

const (
	rdapUserAgent   = "domain-scanner (+https://github.com/xuemian168/domain-scanner)"
	rdapMaxAttempts = 3
	rdapMaxBackoff  = 8 * time.Second
	// rdapPerServer limits concurrent requests to one registry; several
	// registries answer 503 when a client sends too many at once.
	rdapPerServer = 4
	rdapMaxBody   = 256 << 10
	// rdapForbiddenPause is how long a server that answered 403 is left
	// alone. Registries answer 403 to an address over its query quota
	// (CentralNic's firewall, Verisign's "Number of allowed queries
	// exceeded") without a Retry-After; asking on only extends the ban.
	rdapForbiddenPause = 6 * time.Hour
)

// rdapFallbackServers lists registries that run RDAP but are missing from the
// IANA bootstrap file. Entries in the bootstrap file take precedence.
var rdapFallbackServers = map[string]string{
	"li": "https://rdap.nic.ch/",
	"ch": "https://rdap.nic.ch/",
	"de": "https://rdap.denic.de/",
	"io": "https://rdap.identitydigital.services/rdap/",
	"me": "https://rdap.identitydigital.services/rdap/",
	"cx": "https://rdap.nic.cx/",
	"cz": "https://rdap.nic.cz/",
}

// Seams replaced in tests.
var (
	rdapBootstrapURL = "https://data.iana.org/rdap/dns.json"
	rdapHTTPClient   = &http.Client{Timeout: 10 * time.Second}
	sleep            = time.Sleep
	now              = time.Now
)

var (
	rdapServersOnce sync.Once
	rdapServers     map[string]string

	rdapSlotsMu sync.Mutex
	rdapSlots   = map[string]chan struct{}{}

	// rdapBlocked holds hosts that answered 403, or 429 with a Retry-After
	// longer than rdapMaxBackoff (some registries ban an address for hours
	// after a daily quota). Until the time passes they are not asked at all, instead
	// of every lookup waiting through its retries.
	rdapBlockedMu sync.Mutex
	rdapBlocked   = map[string]time.Time{}
)

func blockedUntil(host string) (time.Time, bool) {
	rdapBlockedMu.Lock()
	defer rdapBlockedMu.Unlock()
	until, ok := rdapBlocked[host]
	if ok && !now().Before(until) {
		delete(rdapBlocked, host)
		return time.Time{}, false
	}
	return until, ok
}

func block(host string, until time.Time) {
	rdapBlockedMu.Lock()
	defer rdapBlockedMu.Unlock()
	if until.After(rdapBlocked[host]) {
		rdapBlocked[host] = until
	}
}

// acquireSlot blocks until a request slot for the RDAP server is free and
// returns the function that releases it.
func acquireSlot(host string) func() {
	rdapSlotsMu.Lock()
	slots, ok := rdapSlots[host]
	if !ok {
		slots = make(chan struct{}, rdapPerServer)
		rdapSlots[host] = slots
	}
	rdapSlotsMu.Unlock()
	slots <- struct{}{}
	return func() { <-slots }
}

// RDAPHost returns the host name of the RDAP server for domain's TLD, such
// as "rdap.centralnic.com". TLDs that share a host share its rate limits.
func RDAPHost(domain string) (string, bool) {
	base, ok := rdapServerFor(domain)
	if !ok {
		return "", false
	}
	return hostOf(base), true
}

// hostOf returns the host of an RDAP base URL, or the URL itself if it
// does not parse.
func hostOf(base string) string {
	if u, err := url.Parse(base); err == nil && u.Host != "" {
		return strings.ToLower(u.Host)
	}
	return base
}

// rdapServerFor returns the RDAP base URL (ending in "/") for the domain's TLD.
func rdapServerFor(domain string) (string, bool) {
	rdapServersOnce.Do(loadRDAPServers)
	tld := strings.ToLower(domain[strings.LastIndex(domain, ".")+1:])
	base, ok := rdapServers[tld]
	return base, ok
}

// loadRDAPServers reads the IANA bootstrap file once. If it cannot be fetched,
// only the built-in fallback servers are used.
func loadRDAPServers() {
	servers := make(map[string]string, len(rdapFallbackServers))
	for tld, url := range rdapFallbackServers {
		servers[tld] = url
	}
	defer func() { rdapServers = servers }()

	resp, err := rdapHTTPClient.Get(rdapBootstrapURL)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return
	}
	var bootstrap struct {
		Services [][][]string `json:"services"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&bootstrap); err != nil {
		return
	}
	for _, svc := range bootstrap.Services {
		if len(svc) < 2 || len(svc[1]) == 0 {
			continue
		}
		base := pickHTTPS(svc[1])
		for _, tld := range svc[0] {
			servers[strings.ToLower(tld)] = base
		}
	}
}

// pickHTTPS prefers an https URL and makes sure it ends with "/".
func pickHTTPS(urls []string) string {
	base := urls[0]
	for _, u := range urls {
		if strings.HasPrefix(u, "https://") {
			base = u
			break
		}
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base
}

// rdapLookup asks the domain's registry whether it is registered and, if so,
// what it publishes about the domain's expiry. Rate limits and server errors
// are retried with backoff; a rate limit that persists, or one that asks for a
// longer pause than rdapMaxBackoff, returns rdapLimited, as does 403 (an
// address over its quota), which also blocks the server for
// rdapForbiddenPause. Anything else
// inconclusive returns rdapUnknown so the caller can fall back to DNS/WHOIS.
func rdapLookup(domain string) (rdapStatus, Lifecycle) {
	base, ok := rdapServerFor(domain)
	if !ok {
		return rdapUnknown, Lifecycle{}
	}
	// Limits apply per host: one registry serves many TLDs under paths of
	// the same host (rdap.centralnic.com/xyz/, /fm/, ...).
	host := hostOf(base)
	if _, blocked := blockedUntil(host); blocked {
		return rdapLimited, Lifecycle{}
	}
	release := acquireSlot(host)
	defer release()

	for attempt := 1; attempt <= rdapMaxAttempts; attempt++ {
		req, err := http.NewRequest(http.MethodGet, base+"domain/"+domain, nil)
		if err != nil {
			return rdapUnknown, Lifecycle{}
		}
		req.Header.Set("Accept", "application/rdap+json")
		req.Header.Set("User-Agent", rdapUserAgent)

		resp, err := rdapHTTPClient.Do(req)
		if err != nil {
			if attempt < rdapMaxAttempts {
				sleep(time.Second)
			}
			continue
		}
		var body rdapDomain
		if resp.StatusCode == http.StatusOK {
			// A body that does not decode still means "registered".
			_ = json.NewDecoder(io.LimitReader(resp.Body, rdapMaxBody)).Decode(&body)
		}
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, rdapMaxBody))
		resp.Body.Close()

		switch {
		case resp.StatusCode == http.StatusOK:
			return rdapRegistered, body.lifecycle()
		case resp.StatusCode == http.StatusNotFound:
			return rdapFree, Lifecycle{}
		case resp.StatusCode == http.StatusTooManyRequests:
			if wait, ok := retryAfterSeconds(resp.Header.Get("Retry-After")); ok && wait > rdapMaxBackoff {
				block(host, now().Add(wait))
				return rdapLimited, Lifecycle{}
			}
			if attempt == rdapMaxAttempts {
				return rdapLimited, Lifecycle{}
			}
			sleep(retryAfter(resp.Header.Get("Retry-After"), attempt))
		case resp.StatusCode == http.StatusForbidden:
			block(host, now().Add(rdapForbiddenPause))
			return rdapLimited, Lifecycle{}
		case resp.StatusCode >= 500:
			if attempt < rdapMaxAttempts {
				sleep(retryAfter(resp.Header.Get("Retry-After"), attempt))
			}
		default:
			return rdapUnknown, Lifecycle{}
		}
	}
	return rdapUnknown, Lifecycle{}
}

// retryAfterSeconds parses a Retry-After header given in seconds.
func retryAfterSeconds(h string) (time.Duration, bool) {
	secs, err := strconv.Atoi(strings.TrimSpace(h))
	if err != nil || secs <= 0 {
		return 0, false
	}
	return time.Duration(secs) * time.Second, true
}

// retryAfter returns how long to wait before the next attempt: the
// Retry-After header in seconds if present, otherwise exponential backoff
// (2s, 4s, ...). The result is capped at rdapMaxBackoff.
func retryAfter(h string, attempt int) time.Duration {
	d, ok := retryAfterSeconds(h)
	if !ok {
		d = time.Duration(1<<attempt) * time.Second
	}
	return min(d, rdapMaxBackoff)
}
