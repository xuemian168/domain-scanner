package scanner

import (
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/xuemian168/domain-scanner/internal/generator"
)

// Defaults and limits.
const (
	DefaultLength  = 3
	DefaultSuffix  = ".li"
	DefaultPattern = "D"
	DefaultWorkers = 10
	DefaultDelayMs = 1000

	MaxWorkers      = 200
	MaxExpiringDays = 3650
	MaxLength       = 63 // upper limit of a DNS label

	// LargeScanThreshold is the candidate count above which a performance warning is shown.
	LargeScanThreshold = 1_000_000
)

var suffixRe = regexp.MustCompile(`^\.[a-z0-9-]+(\.[a-z0-9-]+)*$`)

// Config is the complete configuration of a scan, shared by the CLI, wizard and Web UI.
type Config struct {
	Length         int      `json:"length"`
	Suffix         string   `json:"suffix"`
	Pattern        string   `json:"pattern"`
	Regex          string   `json:"regex"`
	Words          []string `json:"-"`        // words in dictionary mode
	DictName       string   `json:"dictName"` // dictionary file name, used for command display and output file names
	Workers        int      `json:"workers"`
	DelayMs        int      `json:"delayMs"`
	ShowRegistered bool     `json:"showRegistered"`
	// ExpiringDays, when above zero, lists registered domains that expire
	// within this many days or are already being deleted (see IsExpiring).
	ExpiringDays int `json:"expiringDays"`
}

// DefaultConfig returns a configuration matching the CLI defaults.
func DefaultConfig() Config {
	return Config{
		Length:  DefaultLength,
		Suffix:  DefaultSuffix,
		Pattern: DefaultPattern,
		Workers: DefaultWorkers,
		DelayMs: DefaultDelayMs,
	}
}

// DictMode reports whether the configuration is in dictionary mode.
func (c Config) DictMode() bool {
	return len(c.Words) > 0 || c.DictName != ""
}

// Normalized returns a normalized copy (leading dot added to the suffix, lowercased, whitespace trimmed).
func (c Config) Normalized() Config {
	out := c
	out.Suffix = strings.ToLower(strings.TrimSpace(out.Suffix))
	if out.Suffix != "" && !strings.HasPrefix(out.Suffix, ".") {
		out.Suffix = "." + out.Suffix
	}
	out.Regex = strings.TrimSpace(out.Regex)
	return out
}

// ValidateSuffix validates a normalized suffix.
func ValidateSuffix(suffix string) error {
	if !suffixRe.MatchString(suffix) {
		return fmt.Errorf("invalid suffix %q (example: .com)", suffix)
	}
	return nil
}

// Validate validates the configuration and returns user-facing error messages.
func (c Config) Validate() error {
	if err := ValidateSuffix(c.Suffix); err != nil {
		return err
	}
	if c.Workers < 1 || c.Workers > MaxWorkers {
		return fmt.Errorf("workers must be between 1 and %d", MaxWorkers)
	}
	if c.DelayMs < 0 {
		return fmt.Errorf("delay must not be negative")
	}
	if c.ExpiringDays < 0 || c.ExpiringDays > MaxExpiringDays {
		return fmt.Errorf("expiring days must be between 0 and %d", MaxExpiringDays)
	}
	if c.DictMode() {
		if len(c.Words) == 0 {
			return generator.ErrEmptyDictionary
		}
	} else {
		if c.Length < 1 || c.Length > MaxLength {
			return fmt.Errorf("length must be between 1 and %d", MaxLength)
		}
		if _, err := generator.Charset(c.Pattern); err != nil {
			return err
		}
	}
	if _, err := generator.CompileRegex(c.Regex); err != nil {
		return err
	}
	_, err := generator.SpaceSize(c.generatorOptions())
	return err
}

func (c Config) generatorOptions() generator.Options {
	return generator.Options{
		Length:  c.Length,
		Suffix:  c.Suffix,
		Pattern: c.Pattern,
		Regex:   c.Regex,
		Words:   c.Words,
	}
}

// Estimate is an estimate of the scan size.
type Estimate struct {
	Total     int64         `json:"total"` // upper bound of candidates before regex filtering
	Duration  time.Duration `json:"-"`     // estimated duration (counts delay only, not network time)
	DurationS float64       `json:"durationSeconds"`
	LargeScan bool          `json:"largeScan"`
	Command   string        `json:"command"`
}

// EstimateScan estimates the scan size. Call Validate first.
func EstimateScan(c Config) Estimate {
	total, _ := generator.SpaceSize(c.generatorOptions())
	// Work in float seconds: the product in nanoseconds overflows int64 for
	// large scans. Duration saturates at its maximum, DurationS keeps the value.
	var secs float64
	if c.Workers > 0 {
		secs = float64(total) * float64(c.DelayMs) / 1000 / float64(c.Workers)
	}
	d := time.Duration(math.MaxInt64)
	if secs < d.Seconds() {
		d = time.Duration(secs * float64(time.Second))
	}
	return Estimate{
		Total:     total,
		Duration:  d,
		DurationS: secs,
		LargeScan: total > LargeScanThreshold,
		Command:   c.Command(),
	}
}

// Preview returns sample matches and the match count after regex filtering.
func Preview(c Config, n int, budget time.Duration) (generator.SampleResult, error) {
	return generator.Sample(c.generatorOptions(), n, budget)
}

// Command builds the equivalent command line to help users learn the CLI.
func (c Config) Command() string {
	parts := []string{"domain-scanner"}
	if c.DictMode() {
		name := c.DictName
		if name == "" {
			name = "words.txt"
		}
		parts = append(parts, "-dict", shellQuote(name))
	} else {
		parts = append(parts, "-l", fmt.Sprint(c.Length), "-p", c.Pattern)
	}
	parts = append(parts, "-s", c.Suffix)
	if c.Regex != "" {
		parts = append(parts, "-r", shellQuote(c.Regex))
	}
	if c.Workers != DefaultWorkers {
		parts = append(parts, "-workers", fmt.Sprint(c.Workers))
	}
	if c.DelayMs != DefaultDelayMs {
		parts = append(parts, "-delay", fmt.Sprint(c.DelayMs))
	}
	if c.ShowRegistered {
		parts = append(parts, "-show-registered")
	}
	if c.ExpiringDays > 0 {
		parts = append(parts, "-expiring", fmt.Sprint(c.ExpiringDays))
	}
	return strings.Join(parts, " ")
}

// shellQuote prefers double quotes (consistent with the README examples and usable on Windows),
// falling back to single quotes when shell special characters are present.
func shellQuote(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\"'$`\\!*?[]{}()<>|&;^") {
		return s
	}
	// a trailing $ (regex anchor) is safe inside double quotes
	if !strings.ContainsAny(strings.TrimSuffix(s, "$"), "\"$`\\!") {
		return `"` + s + `"`
	}
	return `'` + strings.ReplaceAll(s, `'`, `'\''`) + `'`
}

var unsafeFileChars = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

// OutputFile returns the result file name; kind is "available", "registered" or "expiring".
func (c Config) OutputFile(kind string) string {
	tld := strings.TrimPrefix(c.Suffix, ".")
	if c.DictMode() {
		base := strings.TrimSuffix(filepath.Base(c.DictName), filepath.Ext(c.DictName))
		base = strings.Trim(unsafeFileChars.ReplaceAllString(base, "_"), "_")
		if base == "" {
			base = "words"
		}
		return fmt.Sprintf("%s_domains_dict_%s_%s.txt", kind, base, tld)
	}
	return fmt.Sprintf("%s_domains_%s_%d_%s.txt", kind, c.Pattern, c.Length, tld)
}
