package scanner

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xuemian168/domain-scanner/internal/domain"
)

// lifecycleFake reports a lifecycle chosen by the domain's first letter:
// "p" pending delete, "s" expires in 5 days, "l" expires in 2 years,
// "a" available, anything else registered with nothing published.
type lifecycleFake struct{ plainCalls, lifeCalls atomic.Int64 }

func (f *lifecycleFake) Check(d string) (bool, []string, error) {
	f.plainCalls.Add(1)
	available, sigs, _, err := f.CheckLifecycle(d)
	f.lifeCalls.Add(-1)
	return available, sigs, err
}

func (f *lifecycleFake) CheckLifecycle(d string) (bool, []string, domain.Lifecycle, error) {
	f.lifeCalls.Add(1)
	now := time.Now()
	switch d[0] {
	case 'a':
		return true, nil, domain.Lifecycle{}, nil
	case 'p':
		return false, []string{"RDAP"}, domain.Lifecycle{Status: []string{"pending delete"}}, nil
	case 's':
		return false, []string{"RDAP"}, domain.Lifecycle{Expires: now.Add(5 * 24 * time.Hour)}, nil
	case 'l':
		return false, []string{"RDAP"}, domain.Lifecycle{Expires: now.Add(2 * 365 * 24 * time.Hour)}, nil
	default:
		return false, []string{"RDAP"}, domain.Lifecycle{}, nil
	}
}

func dictConfig(words ...string) Config {
	c := DefaultConfig()
	c.Words, c.DictName, c.Suffix, c.DelayMs, c.Workers = words, "w.txt", ".com", 0, 2
	return c
}

func TestRunListsExpiring(t *testing.T) {
	cfg := dictConfig("aa", "pp", "ss", "ll", "xx")
	cfg.ExpiringDays = 30
	f := &lifecycleFake{}
	scan, err := New(cfg, f)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := scan.Run(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := SortExpiring(sum.Expiring)
	if len(got) != 2 || got[0].Domain != "pp.com" || got[1].Domain != "ss.com" {
		t.Fatalf("expiring = %+v", got)
	}
	if f.plainCalls.Load() != 0 || f.lifeCalls.Load() != 5 {
		t.Fatalf("plain=%d life=%d, want lifecycle checks only", f.plainCalls.Load(), f.lifeCalls.Load())
	}
}

func TestRunSkipsLifecycleWhenOff(t *testing.T) {
	f := &lifecycleFake{}
	scan, err := New(dictConfig("pp", "ss"), f)
	if err != nil {
		t.Fatal(err)
	}
	sum, _ := scan.Run(context.Background(), nil)
	if len(sum.Expiring) != 0 || f.plainCalls.Load() != 2 {
		t.Fatalf("expiring=%d plain=%d", len(sum.Expiring), f.plainCalls.Load())
	}
}

func TestRunExpiringWithPlainChecker(t *testing.T) {
	cfg := dictConfig("bb")
	cfg.ExpiringDays = 30
	scan, err := New(cfg, fakeChecker)
	if err != nil {
		t.Fatal(err)
	}
	sum, _ := scan.Run(context.Background(), nil)
	if sum.Checked != 1 || len(sum.Expiring) != 0 {
		t.Fatalf("sum = %+v", sum)
	}
}

func TestIsExpiring(t *testing.T) {
	now := time.Now()
	soon := domain.Lifecycle{Expires: now.Add(time.Hour)}
	cfg := Config{ExpiringDays: 1}
	tests := []struct {
		name string
		cfg  Config
		r    Result
		want bool
	}{
		{"off", Config{}, Result{Lifecycle: soon}, false},
		{"soon", cfg, Result{Lifecycle: soon}, true},
		{"error", cfg, Result{Lifecycle: soon, Err: errors.New("x")}, false},
		{"available", cfg, Result{Lifecycle: soon, Available: true}, false},
		{"nothing published", cfg, Result{}, false},
	}
	for _, tt := range tests {
		if got := tt.cfg.IsExpiring(tt.r, now); got != tt.want {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}

func TestExpiringLineAndSort(t *testing.T) {
	d := func(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }
	rs := []Result{
		{Domain: "c.com", Lifecycle: domain.Lifecycle{Expires: d("2027-02-01")}},
		{Domain: "b.com", Lifecycle: domain.Lifecycle{Expires: d("2027-01-01")}},
		{Domain: "r.com", Lifecycle: domain.Lifecycle{Status: []string{"redemption period"}}},
		{Domain: "p.com", Lifecycle: domain.Lifecycle{Expires: d("2027-09-01"), Status: []string{"pending delete"}}},
		{Domain: "a.com", Lifecycle: domain.Lifecycle{Expires: d("2027-01-01")}},
	}
	got := SortExpiring(rs)
	want := []string{"p.com", "r.com", "a.com", "b.com", "c.com"}
	for i, w := range want {
		if got[i].Domain != w {
			t.Fatalf("order = %v", got)
		}
	}
	if rs[0].Domain != "c.com" {
		t.Fatal("SortExpiring modified its input")
	}
	if l := ExpiringLine(got[0]); l != "p.com\t2027-09-01\tpending delete" {
		t.Errorf("line = %q", l)
	}
	if l := ExpiringLine(got[1]); l != "r.com\t-\tredemption period" {
		t.Errorf("line = %q", l)
	}
	if l := ExpiringLine(got[2]); l != "a.com\t2027-01-01\t-" {
		t.Errorf("line = %q", l)
	}
}

func TestValidateExpiringDays(t *testing.T) {
	for _, days := range []int{-1, MaxExpiringDays + 1} {
		cfg := dictConfig("a")
		cfg.ExpiringDays = days
		if cfg.Validate() == nil {
			t.Errorf("days=%d accepted", days)
		}
	}
	cfg := dictConfig("a")
	cfg.ExpiringDays = 30
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := cfg.Command(); got != "domain-scanner -dict w.txt -s .com -workers 2 -delay 0 -expiring 30" {
		t.Errorf("command = %q", got)
	}
}
