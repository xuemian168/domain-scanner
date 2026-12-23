package cli

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuemian168/domain-scanner/internal/domain"
	"github.com/xuemian168/domain-scanner/internal/scanner"
)

func reader(s string) *bufio.Reader { return bufio.NewReader(strings.NewReader(s)) }

// chdir switches to a temp directory for the duration of the test.
func chdir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	return dir
}

// silence discards stdout for the duration of the test.
func silence(t *testing.T) {
	t.Helper()
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = devnull
	t.Cleanup(func() { os.Stdout = old; devnull.Close() })
}

func TestPrompterString(t *testing.T) {
	silence(t)
	p := NewPrompter(reader("\nbad\ngood\n"))
	v, err := p.String("name", "def", nil)
	if err != nil || v != "def" {
		t.Fatalf("default: %q %v", v, err)
	}
	v, err = p.String("name", "", func(s string) error {
		if s != "good" {
			return errors.New("nope")
		}
		return nil
	})
	if err != nil || v != "good" {
		t.Fatalf("retry: %q %v", v, err)
	}
	if _, err := p.String("name", "", nil); err == nil {
		t.Fatal("expected error on closed input")
	}
}

func TestPrompterIntAndChoice(t *testing.T) {
	silence(t)
	p := NewPrompter(reader("abc\n99\n7\n\n2\n"))
	n, err := p.Int("n", 1, 1, 10)
	if err != nil || n != 7 {
		t.Fatalf("Int = %d %v", n, err)
	}
	c, err := p.Choice("pick", []string{"a", "b"}, 0)
	if err != nil || c != 0 {
		t.Fatalf("default choice = %d %v", c, err)
	}
	c, err = p.Choice("pick", []string{"a", "b"}, 0)
	if err != nil || c != 1 {
		t.Fatalf("choice = %d %v", c, err)
	}
}

func TestConfirm(t *testing.T) {
	silence(t)
	tests := []struct {
		in   string
		def  bool
		want bool
	}{
		{"y\n", false, true},
		{"YES\n", false, true},
		{"\n", true, true},
		{"\n", false, false},
		{"n\n", true, false},
		{"", true, false}, // closed input
	}
	for _, tt := range tests {
		if got := Confirm(reader(tt.in), "ok?", tt.def); got != tt.want {
			t.Errorf("Confirm(%q, %v) = %v", tt.in, tt.def, got)
		}
	}
}

func TestWizardPatternMode(t *testing.T) {
	silence(t)
	// mode=1, suffix=.cx, charset=2 (digits), length=4, regex=^1, advanced=y,
	// workers=5, delay=0, registered=y, expiring=30, start=Enter
	in := "1\ncx\n2\n4\n^1\ny\n5\n0\ny\n30\n\n"
	cfg, ok, err := Wizard(reader(in))
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	want := `domain-scanner -l 4 -p d -s .cx -r "^1" -workers 5 -delay 0 -show-registered -expiring 30`
	if got := cfg.Command(); got != want {
		t.Fatalf("command\n got %s\nwant %s", got, want)
	}
}

func TestWizardDictModeAndCancel(t *testing.T) {
	silence(t)
	dict := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(dict, []byte("alpha\nbeta\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// mode=2, suffix default, missing file then real file, no regex, no advanced, start=n
	in := "2\n\n/nope.txt\n" + dict + "\n\nn\nn\n"
	cfg, ok, err := Wizard(reader(in))
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected cancel")
	}
	if len(cfg.Words) != 2 || cfg.Suffix != ".li" || !cfg.DictMode() {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestWizardInputClosed(t *testing.T) {
	silence(t)
	if _, _, err := Wizard(reader("")); err == nil {
		t.Fatal("expected error")
	}
}

var fakeChecker = scanner.CheckerFunc(func(d string) (bool, []string, error) {
	switch {
	case strings.HasPrefix(d, "a"):
		return true, nil, nil
	case strings.HasPrefix(d, "e"):
		return false, nil, errors.New("timeout")
	default:
		return false, []string{"WHOIS"}, nil
	}
})

func TestRunScanWritesFiles(t *testing.T) {
	silence(t)
	dir := chdir(t)
	cfg := scanner.Config{Length: 1, Suffix: ".li", Pattern: "D", Workers: 3, ShowRegistered: true}
	if err := RunScan(cfg, false, strings.NewReader(""), fakeChecker); err != nil {
		t.Fatal(err)
	}
	avail, err := os.ReadFile(filepath.Join(dir, "available_domains_D_1_li.txt"))
	if err != nil || string(avail) != "a.li\n" {
		t.Fatalf("available file = %q %v", avail, err)
	}
	reg, err := os.ReadFile(filepath.Join(dir, "registered_domains_D_1_li.txt"))
	if err != nil || strings.Count(string(reg), "\n") != 24 {
		t.Fatalf("registered file has %d lines, err %v", strings.Count(string(reg), "\n"), err)
	}
}

func TestRunScanLargeScanDeclined(t *testing.T) {
	silence(t)
	dir := chdir(t)
	cfg := scanner.Config{Length: 7, Suffix: ".li", Pattern: "D", Workers: 1}
	if err := RunScan(cfg, false, strings.NewReader("n\n"), fakeChecker); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("declined scan wrote files: %v", entries)
	}
}

func TestRunScanDictAndInvalid(t *testing.T) {
	silence(t)
	dir := chdir(t)
	cfg := scanner.Config{Words: []string{"apple", "kiwi"}, DictName: "fruit.txt", Suffix: ".com", Workers: 2, Regex: "^a"}
	if err := RunScan(cfg, false, strings.NewReader(""), fakeChecker); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "available_domains_dict_fruit_com.txt")); err != nil || string(b) != "apple.com\n" {
		t.Fatalf("dict output = %q %v", b, err)
	}
	if err := RunScan(scanner.Config{Suffix: "bad suffix"}, true, strings.NewReader(""), fakeChecker); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestPrintResult(t *testing.T) {
	silence(t)
	cfg := scanner.Config{ShowRegistered: true, ExpiringDays: 30}
	now := time.Now()
	soon := domain.Lifecycle{Expires: now.Add(time.Hour)}
	for _, tty := range []bool{true, false} {
		printResult(scanner.Result{Domain: "a.li", Available: true}, cfg, now, tty)
		printResult(scanner.Result{Domain: "b.li", Signatures: []string{"WHOIS"}}, cfg, now, tty)
		printResult(scanner.Result{Domain: "s.li", Signatures: []string{"RDAP"}, Lifecycle: soon}, cfg, now, tty)
		printResult(scanner.Result{Domain: "e.li", Err: errors.New("x")}, cfg, now, tty)
	}
}

// expiringChecker: "p..." is pending delete, "s..." expires tomorrow, the rest
// are registered far in the future.
type expiringChecker struct{}

func (expiringChecker) Check(d string) (bool, []string, error) {
	a, s, _, err := expiringChecker{}.CheckLifecycle(d)
	return a, s, err
}

func (expiringChecker) CheckLifecycle(d string) (bool, []string, domain.Lifecycle, error) {
	switch d[0] {
	case 'p':
		return false, []string{"RDAP"}, domain.Lifecycle{Status: []string{"pending delete"}}, nil
	case 's':
		return false, []string{"RDAP"}, domain.Lifecycle{Expires: time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)}, nil
	}
	return false, []string{"RDAP"}, domain.Lifecycle{Expires: time.Now().AddDate(5, 0, 0)}, nil
}

func TestRunScanWritesExpiringFile(t *testing.T) {
	silence(t)
	dir := chdir(t)
	cfg := scanner.Config{Words: []string{"soon", "far", "pend"}, DictName: "w.txt", Suffix: ".com", Workers: 2, ExpiringDays: 30}
	if err := RunScan(cfg, false, strings.NewReader(""), expiringChecker{}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "expiring_domains_dict_w_com.txt"))
	want := "pend.com\t-\tpending delete\nsoon.com\t2000-01-02\t-\n"
	if err != nil || string(b) != want {
		t.Fatalf("expiring file = %q %v", b, err)
	}
}

func TestHumanDuration(t *testing.T) {
	tests := map[float64]string{
		30:                     "~30 seconds",
		5 * 60:                 "~5 minutes",
		3 * 3600:               "~3.0 hours",
		72 * 3600:              "~3.0 days",
		8921 * 365 * 24 * 3600: "~8921 years", // beyond time.Duration's range
	}
	for sec, want := range tests {
		if got := HumanDuration(sec); got != want {
			t.Errorf("HumanDuration(%v) = %q, want %q", sec, got, want)
		}
	}
}

func TestWriteLinesError(t *testing.T) {
	if err := writeLines(filepath.Join(t.TempDir(), "missing", "x.txt"), []string{"a"}); err == nil {
		t.Fatal("expected error for missing directory")
	}
}
