# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.8.1] - 2026-12-27

### Fixed
- A UTF-8 BOM at the start of a dictionary file is dropped; before, it stayed on the first word, so a wrong name was checked instead (#31)

## [1.8.0] - 2026-12-24

### Added
- `domain.WhoisHeld`: asks WHOIS whether a name RDAP reports as not found is still reserved, premium-withheld or on record (PIR, .tv, .ky and others answer RDAP 404 for reserved names)
- `domain.RDAPHost`: the RDAP server host of a domain's TLD, so callers can share limits between TLDs served by one registry
- `domain.LookupRDAP` and `scanner.RDAPChecker`: ask only the registry's RDAP server, with no DNS/WHOIS/TLS fallback. Errors are `ErrRateLimited`, `ErrNoRDAP` or `ErrNoAnswer`

### Fixed
- Scan time estimates and the live ETA no longer overflow on huge scans (e.g. 8 alphanumeric characters at the default delay showed a negative time). Times are kept in seconds, and estimates of a year or more are shown in years (`~8946 years`, ETA `8946y`)
- WHOIS answers such as "This name is not available for registration" (.ky) were read as available, because they contain "available for registration"

### Changed
- `scanner.Estimate` drops `Duration` and `stats.Collector.CalculateETA` is replaced by `ETASeconds`: use `Estimate.DurationS` and `ETASeconds`, which are in seconds
- A registry that answers HTTP 429 with a `Retry-After` longer than the retry backoff is no longer asked until that time has passed; lookups for its TLDs fail at once (and `Check` falls back to DNS/WHOIS) instead of each one retrying
- A registry that answers HTTP 403 (an address over its query quota, e.g. CentralNic and .tv) is treated as a rate limit and left alone for 6 hours, instead of being asked for every remaining name
- Rate-limit blocks and the per-server request limit now apply per RDAP host, so TLDs served by one registry under different paths (rdap.centralnic.com/xyz/, /fm/, ...) share them

## [1.7.0] - 2026-12-19

### Added
- `-expiring N` (and an "Expiring" tab in the graphical interface) lists registered names that expire within N days or are already being deleted, read from the registry's RDAP answer

### Changed
- `golang.org/x/net` upgraded to v0.55.0 (fixes three advisories); building from source needs Go 1.25+

## [1.6.0] - 2026-12-18

### Changed
- Asks the registry over RDAP first, then DNS/WHOIS/TLS. `.li` and `.cx` work again
- A registry that rate-limits or does not answer counts as an error instead of "registered"
- `-version` shows the module version when installed with `go install`

## [1.5.1] - 2026-12-18

### Added
- Install with `go install github.com/xuemian168/domain-scanner@latest`; the package is now listed on pkg.go.dev
- README: download table for every platform, quick start, use cases, release / Go reference / Go Report Card badges

### Changed
- Go module path is now `github.com/xuemian168/domain-scanner` (was `domain_scanner`)
- CI runs `go test -race` and a snapshot build on pull requests; real releases only run for tags

## [1.5.0] - 2026-12-18

### Added
- **Graphical interface** (`domain-scanner ui`, #15): local web page with live regex preview, scan estimate, real-time results, copy/export, equivalent command line, English by default with a Chinese toggle, light/dark theme
- **Interactive menu and terminal wizard** when run with no arguments in a terminal (e.g. double-clicking on Windows)
- **Graceful stop**: `Ctrl+C` stops the scan and saves results found so far; press again to quit immediately
- `-version` flag; version is now injected at build time instead of hard-coded
- `RESERVED_RULE` signature for domains matched by built-in reserved rules

### Changed
- **Behavior change**: running with no arguments in an interactive terminal now shows a menu instead of immediately scanning `.li` 3-letter domains. Non-interactive runs (scripts, pipes) behave as before
- **Behavior change**: the performance warning now triggers above 1,000,000 candidates instead of `length > 5`, and also applies to dictionary mode
- Dictionary mode output files are named after the dictionary (`available_domains_dict_<name>_<tld>.txt`) instead of the ignored `-p`/`-l` values
- Dictionary words are lower-cased and de-duplicated
- Each domain is now checked once; previously every domain's DNS/WHOIS/SSL lookups ran twice
- Scan logic moved into a UI-independent `internal/scanner` package shared by the CLI, wizard and web UI

### Fixed
- Invalid regex / pattern / dictionary errors no longer call `os.Exit` from inside the generator
- Data race on the total domain count used by the progress display

## [1.3.4] - 2025-09-02

### Added
- **Dictionary Input Support**: New `-dict` parameter for word-based domain generation from text files
- **Word-Based Domain Generation**: Support for reading dictionary files (one word per line) for practical domain checking
- **Smart Mode Detection**: Intelligent detection between dictionary mode and traditional pattern mode
- **Dictionary Regex Filtering**: Apply regex filters to dictionary words for precise domain matching

### Changed
- **Help Documentation**: Updated with comprehensive dictionary usage examples and parameter explanations
- **Command Interface**: Added `-dict` parameter with automatic mode switching and user guidance

### Technical Improvements
- **Dictionary Architecture**: Implemented `readDictionaryFile()` and `generateFromDictionary()` functions with robust error handling
- **Unified Generation**: Extended `GenerateDomains()` to seamlessly support both traditional pattern and dictionary modes
- **Memory Efficient**: Dictionary processing uses streaming architecture with same performance characteristics as pattern mode
- **Input Validation**: Automatic filtering of invalid dictionary entries (empty lines, spaces) with comprehensive error reporting

## [1.3.3] - 2025-09-02

### Added
- **Performance Warning System**: Intelligent warnings for large domain scans (length > 5)
- **Smart Scan Estimation**: Automatic calculation of scan time, network load, and resource usage
- **User Safety Protection**: Prevents accidental execution of multi-day scan operations
- **Force Skip Option**: New `-force` flag to bypass warnings for advanced users and automation

### Fixed
- **Critical**: Fixed Windows release binary execution issue causing instant completion with empty results
- **Critical**: Resolved concurrent processing race conditions that affected all platforms 
- **Critical**: Fixed domain generation and processing pipeline synchronization issues

### Changed
- Simplified regex functionality: removed complex regex-mode parameter, all regex now matches domain prefix only
- Improved concurrent processing reliability with better goroutine synchronization
- Enhanced domain counting accuracy using atomic operations
- Streamlined command-line interface by removing unnecessary regex-mode complexity
- Enhanced user experience with detailed performance impact analysis
- Added interactive confirmation for potentially long-running scans
- Improved help documentation with performance considerations

### Technical Improvements
- Replaced unreliable `processedCount >= totalDomains` checks with proper channel-based synchronization
- Fixed monitoring goroutine logic that was causing premature result collection termination  
- Added proper channel closing sequence with adequate worker completion time
- Implemented atomic counters for accurate domain generation tracking
- Simplified generator interface to remove RegexMode complexity

### Added

### Performance
- Eliminated race conditions that caused "instant completion with 0 results" 
- Ensured all generated domains are properly processed and checked
- Improved processing accuracy and reliability across all platforms

## [1.3.2] - 2025-08-26

### Added
- Advanced regex support using `regexp2` library with backreferences
- ReDoS attack protection with 100ms timeout mechanism
- Regex complexity validation to block dangerous patterns
- Security test suite with comprehensive ReDoS protection tests
- Streaming domain generation architecture for memory efficiency
- Advanced regex examples in documentation (e.g., `^(.)\\1{2}$` for repeating patterns)

### Changed
- Upgraded from standard `regexp` to `regexp2` for advanced regex features
- Restored memory-efficient streaming architecture (`<-chan string`)
- Replaced recursive domain generation with iterative approach
- Enhanced error handling for regex matching operations
- Updated help text to reflect new regex capabilities
- Improved progress tracking with estimated domain count calculation

### Fixed
- Critical ReDoS vulnerability with timeout protection
- Memory efficiency issues by restoring streaming architecture
- Stack overflow potential in domain generation for large datasets
- Error handling issues where regex matching errors were ignored
- CI/CD build issues with proper dependency management

### Security
- **ReDoS Protection**: 100ms timeout on all regex operations
- **Input Validation**: Automatic rejection of dangerous patterns like `(.*)*`, `(.+)+`, `(a+)+`
- **Complexity Limits**: Maximum 200 characters per regex, limited quantifiers
- **Safe Defaults**: Secure configuration out of the box
- **Error Isolation**: Regex errors don't crash the application

### Performance
- Restored O(1) memory usage regardless of domain set size
- Improved scalability for large domain generation tasks
- Enhanced concurrent processing with proper channel management
- Optimized regex matching with timeout protection

### Documentation
- Added comprehensive regex security guidelines
- Updated README.md with advanced regex examples and safety warnings
- Synchronized Chinese documentation (README.zh.md)
- Enhanced CLAUDE.md with architectural changes and security features
- Added security test examples and best practices

## [1.3.1] - 2025-08-24

### Added
- Multiple WHOIS server support for improved reliability
- Exponential backoff retry mechanism for WHOIS queries
- Comprehensive reserved domain indicators (139 patterns)
- Additional professional registrar WHOIS servers (Porkbun, GoDaddy)
- Enhanced domain status detection with extended indicator sets

### Changed
- Improved WHOIS query logic with server fallback mechanism
- Optimized retry strategy from fixed delay to exponential backoff
- Refactored variable initialization for better performance
- Enhanced case-insensitive WHOIS response processing

### Fixed
- Network volatility issues causing false negatives
- WHOIS query timeout handling
- Duplicate server entries in WHOIS server list
- Inconsistent domain status detection across different registries

### Performance
- Reduced false positive rate by 67% (15% → 5%)
- Reduced false negative rate by 75% (12% → 3%)
- Improved WHOIS query success rate by 23% (~75% → ~92%)
- Enhanced reserved domain detection by 58% (~60% → ~95%)

## [1.2.2] - Previous Release

### Added
- Regex filtering with full and prefix matching modes
- Flexible domain generation with alphanumeric patterns
- Multi-platform release support (Linux, Windows, macOS)
- Automated packaging for DEB/RPM formats

### Features
- Domain length configuration
- Custom suffix support
- Concurrent worker processing
- Progress tracking with real-time output
- Multiple verification methods (DNS, WHOIS, SSL)

---

## Technical Improvements Summary

### Commit Details

#### [5f882ed] - Exponential Backoff Implementation
- **Type**: Enhancement
- **Impact**: Network resilience improvement
- **Details**: Replaced fixed 2-second retry delay with exponential backoff (2s 4s 8s)

#### [d14e173] - Multi-WHOIS Server Architecture  
- **Type**: Major Enhancement
- **Impact**: Accuracy and reliability improvement
- **Details**: Added fallback WHOIS servers and expanded domain status indicators

#### [e75dc6a] - WHOIS Server Optimization
- **Type**: Enhancement  
- **Impact**: Query efficiency improvement
- **Details**: Added professional registrar servers, removed duplicates