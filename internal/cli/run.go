// Package cli handles terminal interaction: scan output, performance warnings and the interactive wizard.
package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/xuemian168/domain-scanner/internal/scanner"
	"github.com/xuemian168/domain-scanner/internal/stats"
)

// RunScan runs a scan in the terminal and writes the result files to the
// current directory. If the scan is large and force is false, it asks for
// confirmation on in.
func RunScan(cfg scanner.Config, force bool, in io.Reader, checker scanner.Checker) error {
	scan, err := scanner.New(cfg, checker)
	if err != nil {
		return err
	}
	cfg = scan.Config()
	est := scanner.EstimateScan(cfg)

	if est.LargeScan && !force {
		printLargeScanWarning(cfg, est)
		if !Confirm(bufio.NewReader(in), "Do you want to continue?", false) {
			fmt.Println("Scan cancelled by user.")
			return nil
		}
		fmt.Println()
	}

	printScanHeader(cfg, est)

	ctx, stop := interruptContext()
	defer stop()

	renderer := stats.NewStatusRenderer(scan.Collector())
	renderer.Start()
	isTTY := renderer.IsTTY()

	now := time.Now()
	sum, err := scan.Run(ctx, func(r scanner.Result) { printResult(r, cfg, now, isTTY) })
	renderer.Stop()
	if err != nil {
		return err
	}
	if sum.Canceled {
		fmt.Println("\n\nInterrupted — saving partial results.")
	}
	return saveAndSummarize(cfg, sum)
}

// interruptContext: the first Ctrl+C cancels the scan and saves existing results (in-flight queries must finish first);
// the second Ctrl+C exits immediately.
func interruptContext() (context.Context, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	sigs := make(chan os.Signal, 2)
	signal.Notify(sigs, os.Interrupt)
	go func() {
		if _, ok := <-sigs; !ok {
			return
		}
		fmt.Print("\r\033[K\nStopping — waiting for in-flight queries, then saving results. Press Ctrl+C again to quit immediately.\n")
		cancel()
		if _, ok := <-sigs; ok {
			fmt.Println("\nAborted without saving.")
			os.Exit(130)
		}
	}()
	return ctx, func() {
		signal.Stop(sigs)
		close(sigs)
		cancel()
	}
}

func printScanHeader(cfg scanner.Config, est scanner.Estimate) {
	if cfg.DictMode() {
		fmt.Printf("Checking %d dictionary words with suffix %s using %d workers...\n",
			est.Total, cfg.Suffix, cfg.Workers)
	} else {
		fmt.Printf("Checking estimated %d domains with pattern %s and length %d using %d workers...\n",
			est.Total, cfg.Pattern, cfg.Length, cfg.Workers)
	}
	if cfg.Regex != "" {
		fmt.Printf("Using regex filter: %s\n", cfg.Regex)
	}
}

func printResult(r scanner.Result, cfg scanner.Config, now time.Time, isTTY bool) {
	clear := ""
	if isTTY {
		clear = "\r\033[K"
	}
	switch {
	case r.Err != nil:
		// do not show errors in terminal mode, to avoid disturbing the status bar
		if !isTTY {
			fmt.Printf("[ERROR] %s: %v\n", r.Domain, r.Err)
		}
	case r.Available:
		fmt.Printf("%s[FOUND] %s is AVAILABLE!\n", clear, r.Domain)
	case cfg.IsExpiring(r, now):
		fmt.Printf("%s[EXPIRING] %s\n", clear, strings.ReplaceAll(scanner.ExpiringLine(r), "\t", "  "))
	case cfg.ShowRegistered && !isTTY:
		fmt.Printf("[REG] %s [%s]\n", r.Domain, strings.Join(r.Signatures, ", "))
	}
}

func saveAndSummarize(cfg scanner.Config, sum scanner.Summary) error {
	availableFile := cfg.OutputFile("available")
	if err := writeLines(availableFile, sum.Available); err != nil {
		return err
	}
	registeredFile := cfg.OutputFile("registered")
	if cfg.ShowRegistered {
		if err := writeLines(registeredFile, sum.Registered); err != nil {
			return err
		}
	}

	expiringFile := cfg.OutputFile("expiring")
	if cfg.ExpiringDays > 0 {
		lines := make([]string, 0, len(sum.Expiring))
		for _, r := range scanner.SortExpiring(sum.Expiring) {
			lines = append(lines, scanner.ExpiringLine(r))
		}
		if err := writeLines(expiringFile, lines); err != nil {
			return err
		}
	}

	fmt.Printf("\n\nResults saved to:\n")
	fmt.Printf("- Available domains: %s\n", availableFile)
	if cfg.ShowRegistered {
		fmt.Printf("- Registered domains: %s\n", registeredFile)
	}
	if cfg.ExpiringDays > 0 {
		fmt.Printf("- Expiring domains: %s (domain, expiry date, deletion stage)\n", expiringFile)
	}
	fmt.Printf("\nSummary:\n")
	fmt.Printf("- Total domains checked: %d\n", sum.Checked)
	fmt.Printf("- Available domains: %d\n", len(sum.Available))
	if cfg.ShowRegistered {
		fmt.Printf("- Registered domains: %d\n", len(sum.Registered))
	}
	if cfg.ExpiringDays > 0 {
		fmt.Printf("- Expiring within %d days or being deleted: %d\n", cfg.ExpiringDays, len(sum.Expiring))
	}
	if sum.Errors > 0 {
		fmt.Printf("- Errors: %d\n", sum.Errors)
	}
	return nil
}

func writeLines(path string, lines []string) error {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return fmt.Errorf("failed to write %s: %w", path, err)
	}
	return nil
}

func printLargeScanWarning(cfg scanner.Config, est scanner.Estimate) {
	fmt.Println("\n\033[1;33m⚠️  PERFORMANCE WARNING ⚠️\033[0m")
	fmt.Println("═══════════════════════════════════════════════════════")
	fmt.Printf("You are about to scan up to \033[1;31m%d domains\033[0m with the following settings:\n", est.Total)
	if !cfg.DictMode() {
		fmt.Printf("• Pattern: %s\n", cfg.Pattern)
		fmt.Printf("• Length: %d characters\n", cfg.Length)
	}
	fmt.Printf("• Workers: %d\n", cfg.Workers)
	fmt.Printf("• Delay: %d ms between queries\n", cfg.DelayMs)
	fmt.Println()
	fmt.Println("📊 \033[1;36mEstimated Impact:\033[0m")
	fmt.Printf("• Scan time: at least %s\n", HumanDuration(est.DurationS))
	fmt.Printf("• Network requests: %d total\n", est.Total)
	fmt.Println()
	fmt.Println("💡 \033[1;32mRecommendations:\033[0m")
	fmt.Println("• Use regex filter (-r) to narrow down the search")
	fmt.Println("• Consider shorter domain length (-l)")
	fmt.Println("• Increase workers (-workers) for faster processing")
	fmt.Println("• Decrease delay (-delay) if your network can handle it")
	fmt.Println("• Use -force flag to skip this warning next time")
	fmt.Println("═══════════════════════════════════════════════════════")
}

// HumanDuration formats a duration in seconds as a human-readable string.
// It takes seconds so estimates beyond time.Duration's range (about 292
// years) are shown as they are.
func HumanDuration(sec float64) string {
	const day = 24 * 3600
	switch {
	case sec >= 365*day:
		return fmt.Sprintf("~%.0f years", sec/(365*day))
	case sec >= day:
		return fmt.Sprintf("~%.1f days", sec/day)
	case sec >= 3600:
		return fmt.Sprintf("~%.1f hours", sec/3600)
	case sec >= 60:
		return fmt.Sprintf("~%.0f minutes", sec/60)
	default:
		return fmt.Sprintf("~%.0f seconds", sec)
	}
}
