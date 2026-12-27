English | [中文](./README.zh.md)

# Domain Scanner — Bulk Domain Availability Checker

[![Release](https://img.shields.io/github/v/release/xuemian168/domain-scanner)](https://github.com/xuemian168/domain-scanner/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/xuemian168/domain-scanner/total)](https://github.com/xuemian168/domain-scanner/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/xuemian168/domain-scanner.svg)](https://pkg.go.dev/github.com/xuemian168/domain-scanner)
[![Go Report Card](https://goreportcard.com/badge/github.com/xuemian168/domain-scanner)](https://goreportcard.com/report/github.com/xuemian168/domain-scanner)
[![codecov](https://codecov.io/gh/xuemian168/domain-scanner/branch/main/graph/badge.svg)](https://codecov.io/gh/xuemian168/domain-scanner)
[![Mentioned in Awesome Go](https://awesome.re/mentioned-badge.svg)](https://github.com/avelino/awesome-go)
[![License](https://img.shields.io/badge/license-AGPL--3.0-green.svg)](LICENSE)
[![GitHub Stars](https://img.shields.io/github/stars/xuemian168/domain-scanner.svg?style=social)](https://github.com/xuemian168/domain-scanner/stargazers)

**Find available domain names in bulk.** Domain Scanner generates candidate names — every 3-letter `.li`, every 4-digit `.com`, all words from a dictionary, or anything a regex describes — and asks the registry (RDAP, then DNS, WHOIS and SSL as fallbacks) to tell you which are still free to register. Use it from the **command line** or a **local web UI**, on Windows, macOS and Linux.

Prefer not to install anything? Try the hosted version at **[zli.li](https://zli.li)**.

![Domain Scanner web UI](imgs/web-ui.png)

## Use Cases

- **Find short domains**: all available 2-, 3- or 4-character names under a TLD (`-l 3 -p D -s .li`)
- **Bulk check a word list**: brand ideas, dictionary words or keywords (`-dict words.txt -s .com`)
- **Pattern hunting**: repeated letters like `aaa.li`, names starting with `ab`, letter-digit mixes (`-r "^(.)\\1{2}$"`)
- **Numeric domains**: every available 4-digit `.cz` or `.cx` domain (`-l 4 -p d -s .cz`)
- **Expiring domains**: registered names that expire within N days or are already being deleted (`-dict words.txt -s .com -expiring 30`)
- **Reduce false positives**: a domain is reported available only when the registry (over RDAP, or WHOIS as a fallback) says it is free; if no registry answers, the result is an error, not "available"

## Quick Start

```bash
# 1. Download the binary for your OS from the Releases page (see Installation)
# 2. Open the graphical interface — no commands to remember
domain-scanner ui

# …or scan from the command line: all 3-letter .li domains
domain-scanner -l 3 -s .li -p D
```

## Features

- **Dictionary Input Support**: Generate domains from word lists for practical domain checking
  - Read dictionary files (one word per line) for word-based domain generation
  - Smart mode detection between dictionary and pattern-based generation
  - Regex filtering support for dictionary words
- **Registry-first Verification**: Asks the domain's registry over RDAP first, then falls back to:
  - DNS records (NS, A, MX)
  - WHOIS information
  - SSL certificate verification
- **Advanced Filtering**: Filter domains using powerful regular expressions with regexp2 support
  - Backreferences for patterns like repeating characters
  - Lookarounds and Unicode properties
  - Perl-compatible regex syntax
- **Security Enhanced**: Built-in protection against ReDoS attacks
- **Performance Warning System**: Intelligent warnings for large domain scans with detailed impact analysis
- **Smart Scan Estimation**: Automatic calculation of scan time, network load, and resource usage
- **User Safety Protection**: Prevents accidental execution of multi-day scan operations
- **Concurrent Processing**: Multi-threaded domain checking with configurable worker count
- **Smart Error Handling**: Automatic retry mechanism for failed queries
- **Detailed Results**: Shows verification signatures for registered domains
- **Progress Tracking**: Real-time progress display with current/total count
- **File Output**: Saves results to separate files for available and registered domains
- **Configurable Delay**: Adjustable delay between queries to prevent rate limiting

## Installation

### Download a binary (recommended)

Download the archive for your platform from the [latest release](https://github.com/xuemian168/domain-scanner/releases/latest):

| Platform | File |
|---|---|
| Windows (64-bit) | `domain-scanner_<version>_windows_amd64.zip` |
| macOS (Apple Silicon) | `domain-scanner_<version>_darwin_arm64.gz` |
| macOS (Intel) | `domain-scanner_<version>_darwin_amd64.gz` |
| Linux (x86-64 / ARM64) | `domain-scanner_<version>_linux_amd64.gz` / `_linux_arm64.gz` |

```bash
# macOS / Linux: unpack and make executable
gunzip domain-scanner_*_darwin_arm64.gz
chmod +x domain-scanner_*_darwin_arm64
mv domain-scanner_*_darwin_arm64 /usr/local/bin/domain-scanner
```

On Windows, unzip and double-click `domain-scanner.exe` — a menu lets you open the web UI.

### With Go

```bash
go install github.com/xuemian168/domain-scanner@latest
```

### From source

```bash
git clone https://github.com/xuemian168/domain-scanner.git
cd domain-scanner
go build -o domain-scanner .
```

## Usage

### Graphical interface (no commands to remember)

```bash
domain-scanner ui        # or: go run . ui
```

A local web page opens in your browser. Choose the suffix, character set and length (or upload a dictionary), see a live preview of what your regex matches and how long the scan will take, then press **Start scan**. Available domains appear as they are found and can be copied or exported. The page also shows the **equivalent command line**, so you can rerun the same scan from a script later.

- Running `domain-scanner` with no arguments in a terminal (for example by double-clicking it on Windows) shows a menu: open the graphical interface, or answer a few questions in the terminal.
- The interface is in English by default; click **中文** in the top-right corner to switch (your choice is remembered).
- The server only listens on `127.0.0.1` and every request needs the random token in the printed link, so other machines and other websites cannot use it.
- Options: `-port 8080` to use a fixed port, `-no-browser` to only print the link.

### Command line

```bash
go run main.go [options]
```

Press `Ctrl+C` during a scan to stop and save the results found so far (press it again to quit immediately).

### Options

- `-l int`: Domain length (default: 3)
- `-s string`: Domain suffix (default: .li)
- `-p string`: Domain pattern:
  - `d`: Pure numbers (e.g., 123.li)
  - `D`: Pure letters (e.g., abc.li)
  - `a`: Alphanumeric (e.g., a1b.li)
- `-r string`: Regex filter for domain name prefix (supports advanced regexp2 features)
- `-dict string`: Dictionary file path (one word per line) for word-based domain generation
- `-delay int`: Delay between queries in milliseconds (default: 1000)
- `-workers int`: Number of concurrent workers (default: 10)
- `-show-registered`: Show registered domains in output (default: false)
- `-expiring int`: Also list registered domains that expire within this many days or are already in a deletion stage (auto-renew grace, redemption, pending delete). Uses the registry's RDAP data; `.de`, `.ch` and `.li` publish no expiry date (default: 0, off)
- `-force`: Skip performance warnings for large domain sets (default: false)
- `-h`: Show help information

### Examples

1. Check 3-letter .li domains with 20 workers:
```bash
go run main.go -l 3 -s .li -p D -workers 20
```

2. Check domains with custom delay and workers:
```bash
go run main.go -l 3 -s .li -p D -delay 500 -workers 15
```

3. Show both available and registered domains:
```bash
go run main.go -l 3 -s .li -p D -show-registered
```

4. Use regex filter to match domain prefix:
```bash
go run main.go -l 3 -s .li -p D -r "^[a-z]{2}[0-9]$"
```

5. List word-list `.com` names that expire within 30 days or are being deleted:
```bash
go run main.go -dict words.txt -s .com -expiring 30
```
The tool only finds them. Popular names such as `.com` are usually taken at the moment of release by drop-catching services, so place a backorder with your registrar if you want one.

5. Find domains starting with specific letters:
```bash
go run main.go -l 5 -s .li -p D -r "^abc"
```

6. Use dictionary file for word-based domain checking:
```bash
go run main.go -dict words.txt -s .com
```

7. Use dictionary with regex filter for precise matching:
```bash
go run main.go -dict words.txt -s .com -r "^[a-z]{4,8}$"
```

8. Use advanced regexp2 features (backreferences for repeating patterns):
```bash
# Find domains with pattern like "aaa", "bbb", "ccc" (same letter repeated)
go run main.go -l 3 -s .li -p D -r "^(.)\1{2}$"

# Find domains with pattern like "abab", "cdcd" (two letters repeated)
go run main.go -l 4 -s .li -p D -r "^(..)\1$"
```

9. Skip performance warning for large domain sets:
```bash
go run main.go -l 7 -s .li -p D -force
```

## Performance Warning System

The tool includes an intelligent performance warning system to protect users from accidentally running extremely large scans:

### When Warnings Are Triggered
- Automatically triggered when the scan has more than 1,000,000 candidates (e.g. 5+ letters, 5+ alphanumeric characters, 7+ digits, or a very large dictionary)
- Displays detailed impact analysis before starting the scan

### Warning Information Provided
- **Domain Count**: Exact number of domains to be scanned
- **Time Estimation**: Calculated scan duration based on your settings
- **Network Load**: Total number of network requests that will be made
- **Resource Impact**: Memory and CPU usage warnings

### Example Warning Output
```
⚠️  PERFORMANCE WARNING ⚠️
═══════════════════════════════════════════════════════
You are about to scan 308915776 domains with the following settings:
• Pattern: D (charset size: 26)
• Length: 6 characters
• Workers: 10
• Delay: 1000 ms between queries

📊 Estimated Impact:
• Scan time: ~357.0 days (8580.0 hours)
• Network requests: 308915776 total
• Memory usage: High (processing 308915776 domains)

💡 Recommendations:
• Use regex filter (-r) to narrow down the search
• Consider shorter domain length (-l)
• Increase workers (-workers) for faster processing
• Decrease delay (-delay) if your network can handle it
• Use -force flag to skip this warning next time
═══════════════════════════════════════════════════════

Do you want to continue? (y/N):
```

### Bypassing Warnings
Use the `-force` flag to skip performance warnings:
```bash
go run main.go -l 6 -s .com -p D -force
```

## Output Format

### Progress Display
```
[1/100] Domain abc.com is AVAILABLE!
[2/100] Domain xyz.com is REGISTERED [DNS_NS, WHOIS]
[3/100] Domain 123.com is REGISTERED [DNS_A, SSL]
```

### Verification Signatures
- `RDAP`: The registry's RDAP server reports the domain as registered
- `DNS_NS`: Domain has name server records
- `DNS_A`: Domain has IP address records
- `DNS_MX`: Domain has mail server records
- `WHOIS`: Domain is registered according to WHOIS
- `SSL`: Domain has a valid SSL certificate
- `RESERVED`: WHOIS reports the domain as reserved or restricted
- `RESERVED_RULE`: Matched a built-in reserved rule (well-known brand names, technical prefixes, TLD rules); no network query is made

### Output Files
- Available domains: `available_domains_[pattern]_[length]_[suffix].txt`
- Registered domains: `registered_domains_[pattern]_[length]_[suffix].txt`
- Expiring domains (with `-expiring`): `expiring_domains_[pattern]_[length]_[suffix].txt`, one per line as `domain<TAB>expiry date<TAB>deletion stage` (`-` when not published), names closest to release first
- Dictionary mode: `available_domains_dict_[dictionary name]_[suffix].txt` (so different dictionaries no longer overwrite each other)

## Advanced Regex Features

This tool uses the powerful `regexp2` library, providing advanced regex capabilities:

### Backreferences
Match previously captured groups using `\1`, `\2`, etc. All regex patterns match domain prefix only:
- `^(.)\1{2}$` - Matches domain prefixes like "aaa", "bbb" (same character repeated 3 times)
- `^(..)\1$` - Matches domain prefixes like "abab", "cdcd" (two characters repeated)
- `^(.)(..)\1\2$` - More complex backreference patterns

### Safety Features
- **ReDoS Protection**: Built-in timeout protection (100ms) prevents catastrophic backtracking
- **Input Validation**: Automatically rejects potentially dangerous regex patterns
- **Complexity Limits**: Maximum 200 characters, limited quantifiers
- **Error Handling**: Graceful handling of regex matching errors

### Security Guidelines
⚠️ **Important**: Be careful with complex regex patterns to avoid performance issues.

**Safe patterns:**
```bash
# Simple character classes and quantifiers
-r "^[a-z]{2}[0-9]$"
-r "^(test|demo|temp)"
-r "^[a-z]*[0-9]+$"
```

**Potentially dangerous patterns (automatically blocked):**
```bash
# These patterns are blocked for security
-r "(.*)*"     # Nested quantifiers
-r "(.+)+"     # Catastrophic backtracking
-r "(a+)+"     # ReDoS attack pattern
```

## Accuracy

A live end-to-end test compares the checker with each registry's own RDAP answer on random samples
(brand names, 3- to 11-character names) across 9 TLDs. Results from December 2026; full method,
per-TLD tables and limits in **[docs/BENCHMARK.md](docs/BENCHMARK.md)**.

<img src="docs/img/benchmark_recall.png" alt="Free domains found per TLD, v1.5.1 vs v1.6.0" width="49%"/> <img src="docs/img/benchmark_time.png" alt="Time to check one domain, v1.5.1 vs v1.6.0" width="49%"/>

| Checker | Free names found (recall) | Registered names reported available | Median time per domain |
|---------|---------------------------|-------------------------------------|------------------------|
| v1.5.1 (DNS + WHOIS + TLS), seed 1 | 56 / 87 = 64% (95% CI 53–74%) | 0 / 60 | 50.7 s |
| **v1.6.0 (RDAP first)**, seed 1 | **84 / 84** (95% CI 95.7–100%) | **0 / 58** | **0.3 s** |
| **v1.6.0 (RDAP first)**, seed 2 | **77 / 77** (95% CI 95.3–100%) | **0 / 57** | **0.4 s** |

Read this as "v1.6.0 agreed with the registry on every name in these samples", not as a guarantee:
with about 80 free and 60 registered names per run, the data rule out a miss rate above ~5% and a
false "available" rate above ~6% (both runs together: ~2% and ~3%). The reference answers come from
RDAP, which v1.6.0 also uses, so the test checks that RDAP is read correctly; the v1.5.1 row is the
comparison that does not depend on it.

Limits: a free answer from RDAP does not rule out premium or registry-reserved names. SWITCH (`.li`, `.ch`) rate-limits RDAP strictly and blocks WHOIS, so large `.li` scans need a long `-delay`; refused queries are counted as errors.

Run it yourself (needs network access):

```bash
go test -tags e2e -run TestAccuracy -v -timeout 60m ./internal/domain
# E2E_SEED=2 picks another sample; E2E_TLDS=com,de limits the TLDs
```

## Error Handling

The tool includes robust error handling:
- RDAP queries retry on rate limits (HTTP 429) and server errors, honouring `Retry-After`, with at most 4 parallel requests per registry. A registry that answers 429 with a long `Retry-After` (some ban an address for hours after a daily quota) is not asked again until that time; those domains fall back to DNS/WHOIS
- Automatic retry mechanism for WHOIS queries (3 attempts)
- When a registry refuses to answer (rate limited) or no server answers, the domain is counted as an **error**, not as registered or available — slow down (`-delay`, fewer `-workers`) and scan again
- Timeout settings for SSL certificate checks
- Regex timeout protection (100ms) against ReDoS attacks
- Input validation for regex patterns
- Graceful handling of network issues
- Detailed error reporting

## Contributing

[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](CONTRIBUTING.md)

We welcome contributions from the community! Whether you're fixing bugs, adding new features, improving documentation, or reporting issues, your help is appreciated.

### How to Contribute

1. **Fork the Repository**: Create your own copy of the project
2. **Create a Feature Branch**: Work on your changes in a dedicated branch
3. **Make Your Changes**: Follow our coding guidelines and test thoroughly
4. **Submit a Pull Request**: Describe your changes and link any related issues

For detailed contribution guidelines, development setup, and coding standards, please read our [CONTRIBUTING.md](./CONTRIBUTING.md) file.

### Quick Start for Contributors

```bash
# Fork and clone the repository
git clone https://github.com/YOUR_USERNAME/domain-scanner.git
cd domain-scanner

# Set up development environment
go mod download
go build -o domain-scanner main.go

# Create a feature branch
git checkout -b feature/your-feature-name

# Make changes and test
go run main.go -l 2 -s .test -p D

# Commit and push
git commit -m "feat: your feature description"
git push origin feature/your-feature-name
```

## Star History

![Star History Chart](https://api.star-history.com/svg?repos=xuemian168/domain-scanner&type=Date)

## License

[![AGPL-3.0 License](https://img.shields.io/badge/License-AGPL--3.0-green.svg)](LICENSE)

This project is licensed under the AGPL-3.0 License - see the [LICENSE](LICENSE) file for details. 

## Recent Updates

### v1.8.1 - 2026-12-27
- **Dictionary files saved on Windows**: a UTF-8 BOM at the start of the file (added by some editors, such as Notepad) is dropped, so the first word is checked correctly (thanks @Paradoxicaly, #31)

### v1.8.0 - 2026-12-24
- **Respects registry limits**: a registry that answers 429 with a long `Retry-After`, or 403 (over its query quota, e.g. CentralNic and .tv), is left alone until the ban ends instead of being asked for every remaining name; TLDs served by one registry share the limit
- **Fewer false "available"**: WHOIS answers such as "not available for registration" (.ky) are no longer read as available
- **Huge scans**: the time estimate and live ETA no longer overflow to a negative time; times of a year or more are shown in years (thanks @Branson404, #28)

### v1.7.0 - 2026-12-19
- **Expiring domains**: `-expiring N` (and an "Expiring" tab in the graphical interface) lists registered names that expire within N days or are already being deleted, read from the registry's RDAP answer at no extra query cost
- **Dependencies**: `golang.org/x/net` upgraded to v0.55.0 (fixes three advisories); building from source or with `go install` now needs Go 1.25+

### v1.6.0
- **Registry first**: Asks the registry over RDAP first. In the end-to-end test it found 84 of 84 free names (v1.5.1: 56 of 87) and reported none of 58 registered names as available; the median check took 0.3 s (v1.5.1: 51 s). See [docs/BENCHMARK.md](docs/BENCHMARK.md) for sample sizes and limits
- **`.li` and `.cx` work again**: their WHOIS servers refuse or time out; RDAP answers instead
- **Honest errors**: when a registry rate-limits or no server answers, the domain is counted as an error instead of silently "registered"
- **`go install` version**: `-version` shows the installed module version
- **Tests**: 90%+ coverage, live accuracy test behind the `e2e` build tag, coverage on Codecov
- **API**: removed the unused `domain.CheckDomainAvailability`; use `domain.Check`

### v1.5.1 - 2026-12-18
- **Go install**: `go install github.com/xuemian168/domain-scanner@latest` now works
- **Docs**: Download instructions for every platform, quick start and use cases

### v1.5.0 - 2026-12-18
- **Graphical Interface**: `domain-scanner ui` opens a local web page — no commands to remember (#15)
- **Interactive Menu & Wizard**: Running with no arguments in a terminal offers the web UI or a step-by-step wizard
- **Graceful Stop**: `Ctrl+C` saves the results found so far
- **Faster Checks**: Each domain is now checked once instead of twice

### v1.3.4 - 2025-09-02
- **Dictionary Input**: New `-dict` parameter for word-based domain generation from text files
- **Smart Mode Detection**: Intelligent switching between dictionary and pattern-based generation
- **Enhanced Flexibility**: Support for regex filtering on dictionary words for precise domain matching
- **Practical Usage**: Enable checking of real-world domains using common word lists
- **Documentation**: Comprehensive examples and usage guidelines for dictionary mode

### v1.3.3 - 2025-09-02
- **Performance Warnings**: Intelligent warnings for large domain scans with detailed impact analysis
- **User Safety**: Protection against accidental multi-day scan operations with confirmation prompts
- **Windows Fix**: Resolved critical release binary execution issues causing empty results
- **Stability**: Fixed concurrent processing race conditions across all platforms

### v1.3.2 - 2025-08-26
- **Security**: Added ReDoS attack protection with regex timeout (100ms)
- **Security**: Implemented regex complexity validation and dangerous pattern detection
- **Performance**: Restored memory-efficient streaming architecture
- **Enhancement**: Upgraded to regexp2 for advanced regex features (backreferences, lookarounds)
- **Enhancement**: Added comprehensive regex safety guidelines and examples
- **Stability**: Improved error handling for regex matching operations

### v1.3.1 - 2025-08-24
- **Added**: Multiple WHOIS server support for improved reliability
- **Added**: Exponential backoff retry mechanism for WHOIS queries  
- **Added**: Comprehensive reserved domain indicators (139 patterns)
- **Performance**: Reduced false positive rate by 67% (15% → 5%)
- **Performance**: Improved WHOIS query success rate by 23% (~75% → ~92%)

### v1.3.0
- **Performance Optimizations**: Significantly improved domain checking speed
- **Bug Fixes**: Fixed WHOIS parsing for .de domains and other TLDs
- **Code Quality**: Refactored internal architecture for better maintainability

📋 **[View Complete Changelog](docs/CHANGELOG.md)** - See detailed version history, technical improvements, and all changes.
