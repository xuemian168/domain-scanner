package scanner

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeChecker: names starting with "a" are available, "e" return an error, the rest are registered.
var fakeChecker = CheckerFunc(func(d string) (bool, []string, error) {
	switch d[0] {
	case 'a':
		return true, nil, nil
	case 'e':
		return false, nil, errors.New("boom")
	default:
		return false, []string{"DNS_NS"}, nil
	}
})

func testConfig() Config {
	c := DefaultConfig()
	c.Length, c.Pattern, c.Suffix, c.DelayMs, c.Workers = 2, "D", "li", 0, 4
	return c
}

func TestRun(t *testing.T) {
	cfg := testConfig()
	cfg.ShowRegistered = true
	scan, err := New(cfg, fakeChecker)
	if err != nil {
		t.Fatal(err)
	}
	var calls int
	sum, err := scan.Run(context.Background(), func(Result) { calls++ })
	if err != nil {
		t.Fatal(err)
	}
	if sum.Checked != 676 || calls != 676 {
		t.Fatalf("checked=%d calls=%d, want 676", sum.Checked, calls)
	}
	if len(sum.Available) != 26 || sum.Errors != 26 || len(sum.Registered) != 676-52 {
		t.Fatalf("available=%d errors=%d registered=%d", len(sum.Available), sum.Errors, len(sum.Registered))
	}
	sort.Strings(sum.Available)
	if sum.Available[0] != "aa.li" {
		t.Fatalf("suffix not normalized: %s", sum.Available[0])
	}
	if snap := scan.Collector().Snapshot(); snap.Processed != 676 || snap.Available != 26 {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestRunRegexCorrectsTotal(t *testing.T) {
	cfg := testConfig()
	cfg.Regex = "^b"
	scan, err := New(cfg, fakeChecker)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scan.Run(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for scan.Collector().GetTotalDomains() != 26 {
		if time.Now().After(deadline) {
			t.Fatalf("total = %d, want 26", scan.Collector().GetTotalDomains())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestRunCancel(t *testing.T) {
	cfg := testConfig()
	cfg.Length, cfg.DelayMs = 5, 10
	var n int64
	slow := CheckerFunc(func(string) (bool, []string, error) {
		atomic.AddInt64(&n, 1)
		return false, nil, nil
	})
	scan, err := New(cfg, slow)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	sum, err := scan.Run(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !sum.Canceled || time.Since(start) > 2*time.Second {
		t.Fatalf("canceled=%v elapsed=%v", sum.Canceled, time.Since(start))
	}
	if atomic.LoadInt64(&n) >= 26*26*26*26*26 {
		t.Fatal("scan did not stop early")
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		mut  func(*Config)
		want string
	}{
		{"ok", func(*Config) {}, ""},
		{"suffix", func(c *Config) { c.Suffix = ".c om" }, "suffix"},
		{"workers", func(c *Config) { c.Workers = 0 }, "workers"},
		{"delay", func(c *Config) { c.DelayMs = -1 }, "delay"},
		{"length", func(c *Config) { c.Length = 0 }, "length"},
		{"pattern", func(c *Config) { c.Pattern = "z" }, "pattern"},
		{"regex", func(c *Config) { c.Regex = "[" }, "regex"},
		{"empty dict", func(c *Config) { c.DictName = "w.txt" }, "dictionary"},
		{"dict ignores length", func(c *Config) { c.Words, c.Length, c.Pattern = []string{"x"}, 0, "" }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testConfig()
			tt.mut(&c)
			err := c.Normalized().Validate()
			if (tt.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tt.want)) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestCommand(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{"defaults", DefaultConfig(), "domain-scanner -l 3 -p D -s .li"},
		{"regex double quoted", Config{Length: 3, Pattern: "D", Suffix: ".li", Regex: "^[a-z]{2}[0-9]$", Workers: 10, DelayMs: 1000},
			`domain-scanner -l 3 -p D -s .li -r "^[a-z]{2}[0-9]$"`},
		{"backslash single quoted", Config{Length: 3, Pattern: "D", Suffix: ".li", Regex: `^(.)\1{2}$`, Workers: 10, DelayMs: 1000},
			`domain-scanner -l 3 -p D -s .li -r '^(.)\1{2}$'`},
		{"dict + advanced", Config{DictName: "my words.txt", Words: []string{"a"}, Suffix: ".com", Workers: 20, DelayMs: 500, ShowRegistered: true},
			`domain-scanner -dict "my words.txt" -s .com -workers 20 -delay 500 -show-registered`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.Command(); got != tt.want {
				t.Fatalf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestOutputFile(t *testing.T) {
	c := DefaultConfig()
	if got := c.OutputFile("available"); got != "available_domains_D_3_li.txt" {
		t.Fatalf("pattern mode: %s", got)
	}
	c.DictName, c.Suffix = "/tmp/My Words.txt", ".com"
	if got := c.OutputFile("registered"); got != "registered_domains_dict_My_Words_com.txt" {
		t.Fatalf("dict mode: %s", got)
	}
}

func TestEstimate(t *testing.T) {
	c := DefaultConfig()
	c.Length, c.Pattern = 6, "d"
	est := EstimateScan(c)
	if est.Total != 1_000_000 || est.LargeScan {
		t.Fatalf("est = %+v", est)
	}
	c.Length = 7
	if !EstimateScan(c).LargeScan {
		t.Fatal("expected large scan")
	}
}

// A huge scan with a delay used to overflow time.Duration and report a
// negative or wrapped-around time.
func TestEstimateDurationDoesNotOverflow(t *testing.T) {
	c := DefaultConfig()
	c.Length, c.Pattern, c.DelayMs, c.Workers = 8, "a", 1000, 10 // 36^8 candidates
	est := EstimateScan(c)
	if est.Duration <= 0 || est.DurationS <= 0 {
		t.Fatalf("duration = %v (%vs), want a positive estimate", est.Duration, est.DurationS)
	}
	want := float64(est.Total) * 1000 / 1000 / 10 // seconds
	if est.DurationS < want*0.99 || est.DurationS > want*1.01 {
		t.Fatalf("DurationS = %v, want about %v", est.DurationS, want)
	}
}
