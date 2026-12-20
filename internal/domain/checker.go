// Package domain decides whether a domain name is available for registration.
//
// It asks the registry over RDAP first. When no RDAP server is known or the
// registry does not answer, it falls back to DNS, WHOIS and SSL signals.
package domain

import (
	"crypto/tls"
	"errors"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/xuemian168/domain-scanner/internal/reserved"

	"github.com/likexian/whois"
)

// Errors returned by Check when the registry could not be asked. The domain
// is not reported as available, but it is not known to be registered either.
var (
	// ErrRegistryRefused means the registry rate-limited or refused the query.
	ErrRegistryRefused = errors.New("registry refused the query (rate limited); slow down and retry later")
	// ErrRateLimited means the registry's RDAP server is rate limiting this
	// client; LookupRDAP returns it without asking again until the pause the
	// server requested has passed.
	ErrRateLimited = errors.New("registry RDAP server is rate limiting; retry later")
	// ErrNoRDAP means no RDAP server is known for the domain's TLD.
	ErrNoRDAP = errors.New("no RDAP server for this TLD")
	// ErrNoAnswer means no RDAP or WHOIS server answered.
	ErrNoAnswer = errors.New("no RDAP or WHOIS answer; status unknown")
)

// Network seams, replaced in tests.
var (
	lookupNS   = net.LookupNS
	lookupIP   = net.LookupIP
	lookupMX   = net.LookupMX
	whoisQuery = whois.Whois
	hasTLSCert = func(domain string) bool {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 5 * time.Second}, "tcp", domain+":443",
			&tls.Config{InsecureSkipVerify: true}) // only checks that a certificate is served
		if err != nil {
			return false
		}
		defer conn.Close()
		return len(conn.ConnectionState().PeerCertificates) > 0
	}
)

var (
	// Pre-initialized maps for O(1) lookup
	availableIndicatorsMap   map[string]bool
	unavailableIndicatorsMap map[string]bool
	indicatorsOnce           sync.Once

	// WHOIS servers for domain availability checking
	whoisServers = []string{
		"", // Default flow (IANA lookup)
		"whois.nic.li:43",
		"whois.nic.cx:43", // Christmas Island
		"whois.nic.cz:43", // Czech Republic
		"whois.verisign-grs.com:43",
		"whois.porkbun.com:43",
		"whois.godaddy.com:43",
		"whois.internic.net:43",
	}

	// WHOIS indicators for domain status detection
	registeredIndicators = []string{
		"registrar:",
		"registrant:",
		"creation date:",
		"updated date:",
		"expiration date:",
		"name server:",
		"nserver:",
		"status: connect",
		"changed:",
	}

	reservedIndicators = []string{
		"status: reserved",
		"status: restricted",
		"status: blocked",
		"status: prohibited",
		"status: reserved for registry",
		"status: reserved for registrar",
		"status: reserved for registry operator",
		"status: reserved for future use",
		"status: not available for registration",
		"status: not available for general registration",
		"status: reserved for special purposes",
		"status: reserved for government use",
		"status: reserved for educational institutions",
		"status: reserved for non-profit organizations",
		"status: premium",
		"status: premium domain",
		"status: reserved by registry",
		"status: reserved by registrar",
		"status: reserved by administrator",
		"status: reserved by sponsoring organization",
		"status: reserved by iana",
		"status: reserved by icann",
		"status: trademark protected",
		"status: trademark reservation",
		"status: brand protection",
		"status: dpml block",
		"status: sunrise block",
		"status: landrush block",
		"status: hold",
		"status: frozen",
		"status: locked",
		"status: suspended",
		"status: quarantine",
		"status: redemption",
		"status: grace period",
		"status: pending delete",
		"status: pending restore",
		"status: clienthold",
		"status: serverhold",
		"status: clienttransferprohibited",
		"status: servertransferprohibited",
		"status: clientupdateprohibited",
		"status: serverupdateprohibited",
		"status: clientdeleteprohibited",
		"status: serverdeleteprohibited",
		"status: clientrenewprohibited",
		"status: serverrenewprohibited",
		"registry reserved",
		"registrar reserved",
		"reserved by",
		"reserved for",
		"reserved domain",
		"reserved name",
		"premium domain",
		"premium name",
		"trademark protected",
		"trademark block",
		"brand protection",
		"policy reserved",
		"policy block",
		"regulatory reserved",
		"regulatory block",
		"unavailable for registration",
		"not available for registration",
		"not available for public registration",
		"not available for general registration",
		"registration not permitted",
		"registration prohibited",
		"registration restricted",
		"registration blocked",
		"registration suspended",
		"registration reserved",
		"this domain is reserved",
		"this name is reserved",
		"domain reserved",
		"name reserved",
		"domain blocked",
		"name blocked",
		"domain restricted",
		"name restricted",
		"domain unavailable",
		"name unavailable",
		"domain not available",
		"name not available",
		"domain withheld",
		"name withheld",
		"domain protected",
		"name protected",
		"domain frozen",
		"name frozen",
		"domain locked",
		"name locked",
		"domain suspended",
		"name suspended",
		"domain quarantined",
		"name quarantined",
		"domain on hold",
		"name on hold",
		"domain in grace period",
		"name in grace period",
		"domain pending delete",
		"name pending delete",
		"domain pending restore",
		"name pending restore",
	}

	// WHOIS indicators for domain availability detection
	availableIndicators = []string{
		"no match for", "not found", "no data found", "no entries found",
		"domain not found", "no object found", "no matching record",
		"status: free", "status: available", "is available for registration",
		"domain status: no object found", "no match!!", "not registered",
		"available for registration", "domain available", "available domain",
		"free domain", "domain free", "unregistered domain", "domain unregistered",
		"no match", "not found in database", "no matching record found",
		"domain name not found", "object does not exist", "no such domain",
		"domain status: available", "registration status: available",
		"state: available", "domain state: available", "available for purchase",
		"this domain is available", "domain is available", "can be registered",
		"eligible for registration", "free for registration", "open for registration",
		"ready for registration", "registration available", "status code: 210",
		"status code: 220", "response: 210", "response: 220",
		// .cx specific indicators
		"the queried object does not exist: no object found",
		"the queried object does not exist",
		// .cz specific indicators
		"%error:101: no entries found",
		"%error:101",
	}

	// Error indicators that should NOT be treated as "available"
	// These indicate service issues, not domain availability
	serviceErrorIndicators = []string{
		"the domain name search is temporarily unavailable",
		"temporarily unavailable",
		"service unavailable",
		"please try again later",
		"requests of this client are not permitted",
		"too many requests",
		"rate limit exceeded",
		"query limit exceeded",
		"access denied",
		"connection timeout",
		"service timeout",
	}

	unavailableIndicators = []string{
		"registrar:", "registrant:", "creation date:", "updated date:",
		"expiration date:", "name server:", "nserver:", "status: registered",
		"status: active", "status: ok", "status: connect",
		"status: clienttransferprohibited", "status: servertransferprohibited",
		"domain status: registered", "domain status: active", "registration date:",
		"expiry date:", "registry expiry date:", "registrar registration expiration date:",
		"admin contact:", "tech contact:", "billing contact:", "dnssec:",
		"domain servers in listed order:", "registered domain", "registered on:",
		"expires on:", "last updated on:", "changed:", "holder:", "person:",
		"sponsoring registrar:", "whois server:", "referral url:",
		"registry domain id:", "registrar whois server:", "registrar url:",
		"registrar iana id:", "registrar abuse contact email:",
		"registrar abuse contact phone:", "reseller:", "domain status:",
		"dnssec: unsigned", "dnssec: signed",
		// .cx specific indicators
		"registry expiry date:",
		"domain status: active",
		"registrar url:",
		// .cz specific indicators
		"registered:",
		"expire:",
		"nsset:",
		"admin-c:",
	}
)

// initIndicatorMaps initializes the indicator maps for fast lookup
func initIndicatorMaps() {
	indicatorsOnce.Do(func() {
		// Initialize available indicators map
		availableIndicatorsMap = make(map[string]bool, len(availableIndicators))
		for _, indicator := range availableIndicators {
			availableIndicatorsMap[indicator] = true
		}

		// Initialize unavailable indicators map
		unavailableIndicatorsMap = make(map[string]bool, len(unavailableIndicators))
		for _, indicator := range unavailableIndicators {
			unavailableIndicatorsMap[indicator] = true
		}
	})
}

// CheckDomainSignatures collects registration evidence for domain from DNS
// (NS, A, MX), WHOIS and the TLS certificate on port 443. It is the fallback
// used when the registry cannot be asked over RDAP.
func CheckDomainSignatures(domain string) ([]string, error) {
	var signatures []string

	// 1. Check DNS NS records
	nsRecords, err := lookupNS(domain)
	if err == nil && len(nsRecords) > 0 {
		signatures = append(signatures, "DNS_NS")
	}

	// 2. Check DNS A records
	ipRecords, err := lookupIP(domain)
	if err == nil && len(ipRecords) > 0 {
		signatures = append(signatures, "DNS_A")
	}

	// 3. Check DNS MX records
	mxRecords, err := lookupMX(domain)
	if err == nil && len(mxRecords) > 0 {
		signatures = append(signatures, "DNS_MX")
	}

	// 4. Check WHOIS information with retry
	maxRetries := 3
	baseDelay := 2 * time.Second

	for _, server := range whoisServers {
		for i := 0; i < maxRetries; i++ {
			var result string
			var err error
			if server == "" {
				result, err = whoisQuery(domain)
			} else {
				result, err = whoisQuery(domain, server)
			}

			if err == nil && result != "" {
				resultLower := strings.ToLower(result)
				// Check for registered indicators
				for _, indicator := range registeredIndicators {
					if strings.Contains(resultLower, indicator) {
						signatures = append(signatures, "WHOIS")
						return signatures, nil // Found registered, return immediately
					}
				}

				// Check for reserved indicators
				for _, indicator := range reservedIndicators {
					if strings.Contains(resultLower, indicator) {
						signatures = append(signatures, "RESERVED")
						return signatures, nil // Found reserved, return immediately
					}
				}

				// If we get here, the result was unclear, try next server
				break
			}

			// If there are still retry attempts, use exponential backoff
			if i < maxRetries-1 {
				// Calculate exponential delay: baseDelay * 2^i
				delay := baseDelay * time.Duration(1<<i)
				sleep(delay)
			}
		}
		if server != "" {
			sleep(1 * time.Second) // Delay before trying next server
		}
	}

	// 5. Check SSL certificate with timeout
	if hasTLSCert(domain) {
		signatures = append(signatures, "SSL")
	}

	return signatures, nil
}

// Check reports whether domain is available, together with the evidence used.
//
// Signatures are RESERVED_RULE (built-in reserved rules, no network query),
// RDAP (registered according to the registry), or the fallback signals
// DNS_NS, DNS_A, DNS_MX, WHOIS, RESERVED and SSL.
func Check(domain string) (bool, []string, error) {
	available, signatures, _, err := CheckLifecycle(domain)
	return available, signatures, err
}

// LookupRDAP asks only the registry's RDAP server, with no DNS, WHOIS or TLS
// fallback, so it is cheap and its answer always comes from the registry.
// The error is ErrNoRDAP, ErrRateLimited or ErrNoAnswer when the registry did
// not answer.
func LookupRDAP(domain string) (available bool, life Lifecycle, err error) {
	if _, ok := rdapServerFor(domain); !ok {
		return false, Lifecycle{}, ErrNoRDAP
	}
	switch status, life := rdapLookup(domain); status {
	case rdapRegistered:
		return false, life, nil
	case rdapFree:
		return true, Lifecycle{}, nil
	case rdapLimited:
		return false, Lifecycle{}, ErrRateLimited
	default:
		return false, Lifecycle{}, ErrNoAnswer
	}
}

// CheckLifecycle is Check that also returns what the registry publishes over
// RDAP about a registered domain's expiry. The Lifecycle is zero when the
// domain is available, the registry was not asked over RDAP, or it publishes
// nothing.
func CheckLifecycle(domain string) (bool, []string, Lifecycle, error) {
	if reserved.IsReservedDomain(domain) {
		return false, []string{"RESERVED_RULE"}, Lifecycle{}, nil
	}

	switch status, life := rdapLookup(domain); status {
	case rdapRegistered:
		return false, []string{"RDAP"}, life, nil
	case rdapFree:
		return true, nil, Lifecycle{}, nil
	}

	available, signatures, err := checkFallback(domain)
	return available, signatures, Lifecycle{}, err
}

// checkFallback decides from DNS, WHOIS and SSL when RDAP gave no answer.
func checkFallback(domain string) (bool, []string, error) {
	signatures, err := CheckDomainSignatures(domain)
	if err != nil {
		return false, signatures, err
	}
	if len(signatures) > 0 {
		return false, signatures, nil
	}

	available, err := checkWHOISAvailability(domain)
	return available, signatures, err
}

func checkWHOISAvailability(domain string) (bool, error) {
	maxRetries := 3
	baseDelay := 2 * time.Second
	foundAnyResult := false

	for _, server := range whoisServers {
		for i := 0; i < maxRetries; i++ {
			var result string
			var err error
			if server == "" {
				result, err = whoisQuery(domain)
			} else {
				result, err = whoisQuery(domain, server)
			}

			if err == nil && result != "" {
				foundAnyResult = true
				resultLower := strings.ToLower(result)

				// FIRST: Check for service errors (should NOT be treated as "available")
				if isServiceError(resultLower) {
					// Never treat a refusal as "available"; report it so the
					// user can tell it apart from a registered domain.
					return false, ErrRegistryRefused
				}

				// SECOND: Check for available indicators
				// Only return true if we have explicit "available" signal
				if isAvailableFromWHOIS(resultLower) {
					return true, nil
				}

				// THIRD: Check for unavailable indicators (check both original and lowercase)
				if isUnavailableFromWHOIS(result) || isUnavailableFromWHOIS(resultLower) {
					return false, nil
				}
				break // Move to next server if result is unclear
			}

			// If there are still retry attempts, use exponential backoff
			if i < maxRetries-1 {
				// Calculate exponential delay: baseDelay * 2^i
				delay := baseDelay * time.Duration(1<<i)
				sleep(delay)
			}
		}
		if server != "" {
			sleep(1 * time.Second) // Delay before trying next server
		}
	}

	// CRITICAL CHANGE: Conservative approach to prevent false positives
	// Default to UNAVAILABLE if no clear indication
	// Better to miss a potentially available domain than to report a registered one as available
	if !foundAnyResult {
		// No WHOIS data could be retrieved: the status is unknown.
		return false, ErrNoAnswer
	}

	// WHOIS data was retrieved but couldn't determine status
	// Apply conservative approach: assume NOT available to prevent false positives
	return false, nil
}

func isAvailableFromWHOIS(result string) bool {
	// "not available for registration" contains "available for registration".
	if strings.Contains(result, "not available") || strings.Contains(result, "unavailable for registration") {
		return false
	}
	// Most common patterns first for early return
	if strings.Contains(result, "status: free") ||
		strings.Contains(result, "not found") ||
		strings.Contains(result, "no match") ||
		strings.Contains(result, "status: available") ||
		strings.Contains(result, "no data found") ||
		strings.Contains(result, "is available") {
		return true
	}

	// Less common patterns
	initIndicatorMaps()
	for indicator := range availableIndicatorsMap {
		if strings.Contains(result, indicator) {
			return true
		}
	}

	return false
}

func isUnavailableFromWHOIS(result string) bool {
	// Most common patterns first for early return
	if strings.Contains(result, "registrar:") ||
		strings.Contains(result, "name server:") ||
		strings.Contains(result, "nserver:") ||
		strings.Contains(result, "creation date:") ||
		strings.Contains(result, "status: connect") ||
		strings.Contains(result, "Nserver:") ||
		strings.Contains(result, "Changed:") {
		return true
	}

	// Less common patterns
	initIndicatorMaps()
	for indicator := range unavailableIndicatorsMap {
		if strings.Contains(result, indicator) {
			return true
		}
	}

	return false
}

func isServiceError(result string) bool {
	// Check for service error indicators that should NOT be treated as "available"
	for _, indicator := range serviceErrorIndicators {
		if strings.Contains(result, indicator) {
			return true
		}
	}
	return false
}
