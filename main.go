// Command domain-scanner checks domain name availability using RDAP, with DNS, WHOIS and SSL as fallbacks.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"

	"github.com/xuemian168/domain-scanner/internal/cli"
	"github.com/xuemian168/domain-scanner/internal/generator"
	"github.com/xuemian168/domain-scanner/internal/scanner"
	"github.com/xuemian168/domain-scanner/internal/webui"

	"golang.org/x/term"
)

// Injected by GoReleaser via -ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func init() {
	version = resolveVersion(version, debug.ReadBuildInfo)
}

// resolveVersion falls back to the module version recorded by `go install`
// when the binary was not built by GoReleaser.
func resolveVersion(v string, read func() (*debug.BuildInfo, bool)) string {
	if v != "dev" {
		return v
	}
	if info, ok := read(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return v
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "ui" {
		showMOTD()
		return runUI(os.Args[2:])
	}

	// With no arguments in an interactive terminal (e.g. double-clicked on Windows), show the menu instead of scanning with defaults.
	if len(os.Args) == 1 && isInteractive() {
		showMOTD()
		return runMenu()
	}

	showMOTD()
	return runFlags(os.Args[1:])
}

func isInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func runFlags(args []string) error {
	fs := flag.NewFlagSet("domain-scanner", flag.ContinueOnError)
	fs.Usage = printHelp
	def := scanner.DefaultConfig()
	length := fs.Int("l", def.Length, "Domain length")
	suffix := fs.String("s", def.Suffix, "Domain suffix")
	pattern := fs.String("p", def.Pattern, "Domain pattern (d: numbers, D: letters, a: alphanumeric)")
	regexFilter := fs.String("r", "", "Regex filter for domain names")
	dictFile := fs.String("dict", "", "Dictionary file path (one word per line)")
	delay := fs.Int("delay", def.DelayMs, "Delay between queries in milliseconds")
	workers := fs.Int("workers", def.Workers, "Number of concurrent workers")
	showRegistered := fs.Bool("show-registered", false, "Show registered domains in output")
	expiring := fs.Int("expiring", 0, "List registered domains expiring within this many days (0: off)")
	force := fs.Bool("force", false, "Skip performance warnings for large domain sets")
	help := fs.Bool("h", false, "Show help information")
	showVersion := fs.Bool("version", false, "Show version")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if *help {
		printHelp()
		return nil
	}
	if *showVersion {
		fmt.Printf("domain-scanner %s (%s, %s)\n", version, commit, date)
		return nil
	}

	cfg := scanner.Config{
		Length:         *length,
		Suffix:         *suffix,
		Pattern:        *pattern,
		Regex:          *regexFilter,
		Workers:        *workers,
		DelayMs:        *delay,
		ShowRegistered: *showRegistered,
		ExpiringDays:   *expiring,
	}
	if *dictFile != "" {
		words, err := generator.ReadDictionaryFile(*dictFile)
		if err != nil {
			return err
		}
		cfg.Words = words
		cfg.DictName = filepath.Clean(*dictFile)
		if *length != def.Length || *pattern != def.Pattern {
			fmt.Println("Note: When using dictionary mode, -l and -p parameters are ignored")
		}
	}
	return cli.RunScan(cfg, *force, os.Stdin, scanner.NetworkChecker)
}

func runMenu() error {
	r := bufio.NewReader(os.Stdin)
	choice, err := cli.NewPrompter(r).Choice("What would you like to do?", []string{
		"Open the graphical interface in your browser (recommended)",
		"Answer a few questions here in the terminal",
		"Show command-line help",
	}, 0)
	if err != nil {
		return err
	}
	switch choice {
	case 0:
		return runUI(nil)
	case 1:
		cfg, ok, err := cli.Wizard(r)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("Scan cancelled.")
			return nil
		}
		fmt.Println()
		return cli.RunScan(cfg, true, os.Stdin, scanner.NetworkChecker) // the wizard already showed the estimate
	default:
		printHelp()
		return nil
	}
}

func runUI(args []string) error {
	fs := flag.NewFlagSet("domain-scanner ui", flag.ContinueOnError)
	port := fs.Int("port", 0, "Port to listen on (0 = random free port)")
	noBrowser := fs.Bool("no-browser", false, "Do not open the browser automatically")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}

	srv, err := webui.New(webui.Options{
		Addr:    fmt.Sprintf("127.0.0.1:%d", *port),
		Version: version,
		Checker: scanner.NetworkChecker,
	})
	if err != nil {
		return err
	}
	ln, url, err := srv.Listen()
	if err != nil {
		return err
	}

	fmt.Println("Web interface is running. Open this link in your browser:")
	fmt.Printf("\n  \033[1;32m%s\033[0m\n\n", url)
	fmt.Println("Keep this window open while scanning. Press Ctrl+C to quit.")
	if !*noBrowser {
		if err := webui.OpenBrowser(url); err != nil {
			fmt.Printf("(Could not open the browser automatically: %v)\n", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return srv.Serve(ctx, ln)
}

func printHelp() {
	fmt.Println("Domain Scanner - A tool to check domain availability")
	fmt.Println("\nUsage:")
	fmt.Println("  domain-scanner                 Interactive menu (when run in a terminal)")
	fmt.Println("  domain-scanner ui [options]    Open the graphical interface in your browser")
	fmt.Println("  domain-scanner [options]       Scan from the command line")
	fmt.Println("\nUI options:")
	fmt.Println("  -port int    Port to listen on (default: random free port)")
	fmt.Println("  -no-browser  Do not open the browser automatically")
	fmt.Println("\nScan options:")
	fmt.Println("  -l int      Domain length (default: 3)")
	fmt.Println("  -s string   Domain suffix (default: .li)")
	fmt.Println("  -p string   Domain pattern:")
	fmt.Println("              d: Pure numbers (e.g., 123.li)")
	fmt.Println("              D: Pure letters (e.g., abc.li)")
	fmt.Println("              a: Alphanumeric (e.g., a1b.li)")
	fmt.Println("  -r string   Regex filter for domain name prefix")
	fmt.Println("  -dict string Dictionary file path (one word per line)")
	fmt.Println("  -delay int  Delay between queries in milliseconds (default: 1000)")
	fmt.Println("  -workers int Number of concurrent workers (default: 10)")
	fmt.Println("  -show-registered Show registered domains in output (default: false)")
	fmt.Println("  -expiring int Also list registered domains that expire within this many days")
	fmt.Println("              or are already being deleted (needs RDAP; .de/.ch/.li publish no date)")
	fmt.Println("  -force      Skip performance warnings for large domain sets (default: false)")
	fmt.Println("  -version    Show version")
	fmt.Println("  -h          Show help information")
	fmt.Println("\nExamples:")
	fmt.Println("  1. Open the graphical interface:")
	fmt.Println("     domain-scanner ui")
	fmt.Println("\n  2. Check 3-letter .li domains with 20 workers:")
	fmt.Println("     domain-scanner -l 3 -s .li -p D -workers 20")
	fmt.Println("\n  3. Show both available and registered domains:")
	fmt.Println("     domain-scanner -l 3 -s .li -p D -show-registered")
	fmt.Println("\n  4. Use regex filter to match domain prefix:")
	fmt.Println("     domain-scanner -l 3 -s .li -p D -r \"^[a-z]{2}[0-9]$\"")
	fmt.Println("\n  5. Use dictionary file to check word-based domains:")
	fmt.Println("     domain-scanner -dict words.txt -s .com")
	fmt.Println("\n  6. Skip performance warning for large domain sets:")
	fmt.Println("     domain-scanner -l 7 -s .li -p D -force")
	fmt.Println("\n  7. Find words.txt .com names that expire within 30 days or are being deleted:")
	fmt.Println("     domain-scanner -dict words.txt -s .com -expiring 30")
	fmt.Println("\nTip: Press Ctrl+C during a scan to stop and save the results found so far.")
}

func showMOTD() {
	fmt.Println("\033[1;36m")
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Printf("║  Domain Scanner %-43s║\n", version)
	fmt.Println("║                                                            ║")
	fmt.Println("║  A powerful tool for checking domain name availability     ║")
	fmt.Println("║                                                            ║")
	fmt.Println("║  Developer: www.ict.run                                    ║")
	fmt.Println("║  GitHub:    https://github.com/xuemian168/domain-scanner   ║")
	fmt.Println("║  License:   AGPL-3.0                                       ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println("\033[0m")
}
