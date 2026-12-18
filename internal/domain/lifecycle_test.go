package domain

import (
	"net/http"
	"testing"
	"time"
)

func TestCheckLifecycleParsesRDAP(t *testing.T) {
	fakeNet{rdap: func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/rdap+json")
		_, _ = w.Write([]byte(`{"status":["client hold","Redemption Period"],
			"events":[{"eventAction":"registration","eventDate":"2001-01-01T00:00:00Z"},
			          {"eventAction":"expiration","eventDate":"2027-01-05T04:00:00+02:00"}]}`))
	}}.install(t)

	avail, sigs, life, err := CheckLifecycle("qzxv.test")
	if err != nil || avail || len(sigs) != 1 || sigs[0] != "RDAP" {
		t.Fatalf("got %v %v %v", avail, sigs, err)
	}
	if want := time.Date(2027, 1, 5, 2, 0, 0, 0, time.UTC); !life.Expires.Equal(want) {
		t.Errorf("Expires = %v, want %v", life.Expires, want)
	}
	if life.Stage() != StageRedemption {
		t.Errorf("Stage = %q", life.Stage())
	}
}

func TestCheckLifecycleUndecodableBodyStillRegistered(t *testing.T) {
	fakeNet{rdap: func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not json")) }}.install(t)
	avail, sigs, life, err := CheckLifecycle("qzxv.test")
	if err != nil || avail || sigs[0] != "RDAP" || !life.Expires.IsZero() || life.Stage() != "" {
		t.Fatalf("got %v %v %+v %v", avail, sigs, life, err)
	}
}

func TestLifecycleStage(t *testing.T) {
	tests := []struct {
		status []string
		want   string
	}{
		{nil, ""},
		{[]string{"active", "client transfer prohibited"}, ""},
		{[]string{"auto renew period"}, StageAutoRenew},
		{[]string{"redemption period", "pending delete"}, StagePendingDelete},
		{[]string{" PENDING DELETE "}, StagePendingDelete},
	}
	for _, tt := range tests {
		if got := (Lifecycle{Status: tt.status}).Stage(); got != tt.want {
			t.Errorf("Stage(%v) = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestLifecycleExpiresWithin(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	month := 30 * 24 * time.Hour
	tests := []struct {
		name string
		life Lifecycle
		want bool
	}{
		{"nothing published", Lifecycle{}, false},
		{"expires inside window", Lifecycle{Expires: now.Add(10 * 24 * time.Hour)}, true},
		{"already expired", Lifecycle{Expires: now.Add(-time.Hour)}, true},
		{"expires after window", Lifecycle{Expires: now.Add(2 * month)}, false},
		{"deletion stage without date", Lifecycle{Status: []string{"pending delete"}}, true},
		{"deletion stage beats far date", Lifecycle{Expires: now.Add(11 * month), Status: []string{"auto renew period"}}, true},
	}
	for _, tt := range tests {
		if got := tt.life.ExpiresWithin(now, month); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestRDAPDomainLifecycleBadDate(t *testing.T) {
	var r rdapDomain
	r.Events = append(r.Events, struct {
		Action string `json:"eventAction"`
		Date   string `json:"eventDate"`
	}{"expiration", "soon"})
	if l := r.lifecycle(); !l.Expires.IsZero() {
		t.Fatalf("Expires = %v, want zero", l.Expires)
	}
}
