package domain

import (
	"strings"
	"time"
)

// whoisHeldTries is how many times WhoisHeld asks before giving up.
const whoisHeldTries = 2

// WhoisHeld asks the registry's WHOIS server whether a name that RDAP
// reports as not found is nevertheless unavailable: reserved by the
// registry, withheld as premium, or still on record. RDAP answers 404 for
// such names at many registries, so a 404 alone does not mean the name can
// be registered.
//
// It returns ErrRegistryRefused when the server refuses or is busy and
// ErrNoAnswer when it gives nothing, so callers can tell "free" from
// "unknown".
func WhoisHeld(domain string) (bool, error) {
	for i := 0; i < whoisHeldTries; i++ {
		result, err := whoisQuery(domain)
		if err == nil && result != "" {
			return whoisSaysHeld(strings.ToLower(result))
		}
		if i < whoisHeldTries-1 {
			sleep(2 * time.Second)
		}
	}
	return false, ErrNoAnswer
}

// whoisSaysHeld classifies a lower-cased WHOIS answer. Reservation wording
// is checked before availability wording because "not available for
// registration" contains "available for registration".
func whoisSaysHeld(result string) (bool, error) {
	switch {
	case isServiceError(result):
		return false, ErrRegistryRefused
	case hasAny(result, reservedIndicators):
		return true, nil
	case isAvailableFromWHOIS(result):
		return false, nil
	case isUnavailableFromWHOIS(result):
		return true, nil
	default:
		return false, nil // nothing recognisable: trust the registry's RDAP 404
	}
}

func hasAny(s string, needles []string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}
