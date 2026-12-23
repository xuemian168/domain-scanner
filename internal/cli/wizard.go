package cli

import (
	"bufio"
	"fmt"
	"path/filepath"
	"time"

	"github.com/xuemian168/domain-scanner/internal/generator"
	"github.com/xuemian168/domain-scanner/internal/scanner"
)

var patternCodes = []string{"D", "d", "a"}

// Wizard builds a scan configuration by asking step-by-step questions and prints the equivalent command at the end.
// It returns ok=false if the user cancels.
func Wizard(r *bufio.Reader) (cfg scanner.Config, ok bool, err error) {
	p := NewPrompter(r)
	cfg = scanner.DefaultConfig()

	fmt.Println("\n── Scan wizard (press Enter to accept the default) ──")

	mode, err := p.Choice("\nHow should domains be generated?", []string{
		"Combinations of characters (e.g. abc.li)",
		"Words from a dictionary file (one per line)",
	}, 0)
	if err != nil {
		return cfg, false, err
	}

	suffix, err := p.String("\nDomain suffix", cfg.Suffix, func(s string) error {
		c := scanner.Config{Suffix: s}.Normalized()
		return scanner.ValidateSuffix(c.Suffix)
	})
	if err != nil {
		return cfg, false, err
	}
	cfg.Suffix = suffix

	if mode == 1 {
		path, err := p.String("Dictionary file path", "", func(s string) error {
			_, err := generator.ReadDictionaryFile(s)
			return err
		})
		if err != nil {
			return cfg, false, err
		}
		cfg.Words, _ = generator.ReadDictionaryFile(path)
		cfg.DictName = filepath.Clean(path)
		fmt.Printf("  ✓ %d words loaded\n", len(cfg.Words))
	} else {
		pat, err := p.Choice("\nCharacter set", []string{
			"Letters a-z",
			"Digits 0-9",
			"Letters and digits",
		}, 0)
		if err != nil {
			return cfg, false, err
		}
		cfg.Pattern = patternCodes[pat]
		if cfg.Length, err = p.Int("Length (characters before the suffix)", cfg.Length, 1, scanner.MaxLength); err != nil {
			return cfg, false, err
		}
	}

	cfg.Regex, err = p.String("Regex filter on the name, e.g. ^ab (Enter to skip)", "", func(s string) error {
		_, err := generator.CompileRegex(s)
		return err
	})
	if err != nil {
		return cfg, false, err
	}

	if Confirm(r, "Change advanced settings (workers / delay / registered / expiring lists)?", false) {
		if cfg.Workers, err = p.Int("Workers", cfg.Workers, 1, scanner.MaxWorkers); err != nil {
			return cfg, false, err
		}
		if cfg.DelayMs, err = p.Int("Delay between queries per worker (ms)", cfg.DelayMs, 0, 60_000); err != nil {
			return cfg, false, err
		}
		cfg.ShowRegistered = Confirm(r, "Also save registered domains?", false)
		if cfg.ExpiringDays, err = p.Int("List registered domains expiring within N days (0 = off)", 0, 0, scanner.MaxExpiringDays); err != nil {
			return cfg, false, err
		}
	}

	cfg = cfg.Normalized()
	if err := cfg.Validate(); err != nil {
		return cfg, false, err
	}
	printPlan(cfg)
	return cfg, Confirm(r, "Start scanning?", true), nil
}

func printPlan(cfg scanner.Config) {
	est := scanner.EstimateScan(cfg)
	fmt.Println("\n── Summary ──")
	fmt.Printf("Candidates : %d\n", est.Total)
	if cfg.Regex != "" {
		if res, err := scanner.Preview(cfg, 5, 300*time.Millisecond); err == nil {
			if res.Exhausted {
				fmt.Printf("After regex: %d\n", res.Matched)
			}
			fmt.Printf("Examples   : %v\n", res.Samples)
		}
	}
	fmt.Printf("Est. time  : at least %s\n", HumanDuration(est.DurationS))
	fmt.Printf("\nNext time you can run this directly:\n  \033[1;32m%s\033[0m\n", est.Command)
}
