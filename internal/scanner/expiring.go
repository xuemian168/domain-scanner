package scanner

import (
	"sort"
	"strings"
	"time"

	"github.com/xuemian168/domain-scanner/internal/domain"
)

// stageRank orders deletion stages by how soon the name is released.
var stageRank = map[string]int{
	domain.StagePendingDelete: 0,
	domain.StageRedemption:    1,
	domain.StageAutoRenew:     2,
	"":                        3,
}

// IsExpiring reports whether r is a registered domain that the scan lists as
// expiring: the registry says it expires within ExpiringDays of now, or that
// it is already in a deletion stage (auto renew, redemption, pending delete).
func (c Config) IsExpiring(r Result, now time.Time) bool {
	if c.ExpiringDays <= 0 || r.Err != nil || r.Available {
		return false
	}
	return r.Lifecycle.ExpiresWithin(now, time.Duration(c.ExpiringDays)*24*time.Hour)
}

// ExpiringLine formats r for the expiring results file:
// domain, expiration date (or "-"), deletion stage (or "-"), tab-separated.
func ExpiringLine(r Result) string {
	date, stage := "-", r.Lifecycle.Stage()
	if !r.Lifecycle.Expires.IsZero() {
		date = r.Lifecycle.Expires.Format("2006-01-02")
	}
	if stage == "" {
		stage = "-"
	}
	return strings.Join([]string{r.Domain, date, stage}, "\t")
}

// SortExpiring returns a copy of rs ordered by how soon each name may be
// released: domains in a deletion stage first (pending delete, redemption,
// auto renew), then by expiration date, then by name.
func SortExpiring(rs []Result) []Result {
	out := append([]Result(nil), rs...)
	rank := func(r Result) int { return stageRank[r.Lifecycle.Stage()] }
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra < rb
		}
		if !a.Lifecycle.Expires.Equal(b.Lifecycle.Expires) {
			return a.Lifecycle.Expires.Before(b.Lifecycle.Expires)
		}
		return a.Domain < b.Domain
	})
	return out
}
