package domain

import (
	"strings"
	"time"
)

// RDAP status values (RFC 8056) for the stages a lapsed domain passes through
// before the registry deletes it and the name can be registered again.
const (
	StageAutoRenew     = "auto renew period" // expired; the registrar may still renew or delete it
	StageRedemption    = "redemption period" // deleted by the registrar; only the old holder can restore it
	StagePendingDelete = "pending delete"    // will be released, usually within 5 days
)

// deletionStages is ordered from closest to release to furthest.
var deletionStages = []string{StagePendingDelete, StageRedemption, StageAutoRenew}

// Lifecycle is what the registry publishes over RDAP about a registered
// domain's expiry. Some registries (for example .de, .ch and .li) publish
// neither an expiration date nor deletion stages.
type Lifecycle struct {
	Expires time.Time `json:"expires,omitempty"` // zero when not published
	Status  []string  `json:"status,omitempty"`  // RDAP status values
}

// Stage returns the deletion stage closest to release found in Status, or ""
// when the domain is in none.
func (l Lifecycle) Stage() string {
	for _, stage := range deletionStages {
		for _, s := range l.Status {
			if strings.EqualFold(strings.TrimSpace(s), stage) {
				return stage
			}
		}
	}
	return ""
}

// ExpiresWithin reports whether the domain is in a deletion stage or its
// published expiration date falls before now+d.
func (l Lifecycle) ExpiresWithin(now time.Time, d time.Duration) bool {
	if l.Stage() != "" {
		return true
	}
	return !l.Expires.IsZero() && l.Expires.Before(now.Add(d))
}

// rdapDomain is the part of an RDAP domain response (RFC 9083) that is read.
type rdapDomain struct {
	Status []string `json:"status"`
	Events []struct {
		Action string `json:"eventAction"`
		Date   string `json:"eventDate"`
	} `json:"events"`
}

// lifecycle extracts the expiration date and status values. A date that does
// not parse is left zero.
func (r rdapDomain) lifecycle() Lifecycle {
	l := Lifecycle{Status: r.Status}
	for _, e := range r.Events {
		if strings.EqualFold(e.Action, "expiration") {
			if t, err := time.Parse(time.RFC3339, e.Date); err == nil {
				l.Expires = t.UTC()
			}
			break
		}
	}
	return l
}
