// Package generator produces candidate domain names from patterns, regexes and dictionaries.
package generator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dlclark/regexp2"
)

const (
	letters = "abcdefghijklmnopqrstuvwxyz"
	numbers = "0123456789"

	regexMatchTimeout = 100 * time.Millisecond
	maxRegexLength    = 200
	maxQuantifiers    = 5
)

// Options describes the set of domains to generate.
// When Words is non-empty the generator is in dictionary mode and Length and Pattern are ignored.
type Options struct {
	Length  int
	Suffix  string
	Pattern string // d: digits, D: letters, a: letters and digits
	Regex   string // matches the domain prefix only
	Words   []string
}

// DomainGenerator holds the generated domains and count information.
type DomainGenerator struct {
	Domains    <-chan string
	TotalCount int64           // upper bound of the generation space (before regex filtering)
	Generated  *int64          // number actually generated (atomic)
	Done       <-chan struct{} // closed when generation finishes (including cancellation)
}

// Charset returns the character set for pattern.
func Charset(pattern string) (string, error) {
	switch pattern {
	case "d":
		return numbers, nil
	case "D":
		return letters, nil
	case "a":
		return letters + numbers, nil
	default:
		return "", fmt.Errorf("invalid pattern %q: use d (numbers), D (letters) or a (alphanumeric)", pattern)
	}
}

// SpaceSize returns the upper bound of candidates before regex filtering.
func SpaceSize(opts Options) (int64, error) {
	if len(opts.Words) > 0 {
		return int64(len(opts.Words)), nil
	}
	charset, err := Charset(opts.Pattern)
	if err != nil {
		return 0, err
	}
	if opts.Length <= 0 {
		return 0, fmt.Errorf("length must be positive")
	}
	total := int64(1)
	for i := 0; i < opts.Length; i++ {
		total *= int64(len(charset))
		if total < 0 || total > 1<<53 {
			return 0, fmt.Errorf("length %d is too large for pattern %s", opts.Length, opts.Pattern)
		}
	}
	return total, nil
}

// CompileRegex validates and compiles a regex; an empty string returns nil.
func CompileRegex(pattern string) (*regexp2.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	if err := validateRegexComplexity(pattern); err != nil {
		return nil, fmt.Errorf("regex pattern rejected: %w", err)
	}
	regex, err := regexp2.Compile(pattern, regexp2.None)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}
	regex.MatchTimeout = regexMatchTimeout
	return regex, nil
}

// Generate starts the generator goroutine. When ctx is canceled it stops generating and closes the channel.
func Generate(ctx context.Context, opts Options) (*DomainGenerator, error) {
	total, err := SpaceSize(opts)
	if err != nil {
		return nil, err
	}
	regex, err := CompileRegex(opts.Regex)
	if err != nil {
		return nil, err
	}

	domainChan := make(chan string, 1000)
	done := make(chan struct{})
	var generated int64

	emit := func(name string) bool {
		if !matches(regex, name) {
			return true
		}
		select {
		case domainChan <- name + opts.Suffix:
			atomic.AddInt64(&generated, 1)
			return true
		case <-ctx.Done():
			return false
		}
	}

	go func() {
		defer close(done)
		defer close(domainChan)
		forEachCandidate(ctx, opts, emit)
	}()

	return &DomainGenerator{Domains: domainChan, TotalCount: total, Generated: &generated, Done: done}, nil
}

// SampleResult is the result of a regex preview.
type SampleResult struct {
	Samples   []string // first N matching domains
	Matched   int64    // number of matches within the scanned range
	Scanned   int64    // number of candidates scanned
	Exhausted bool     // true means the full space was scanned and Matched is exact
}

// Sample scans the candidate space within a time budget, for live preview in the UI.
func Sample(opts Options, n int, budget time.Duration) (SampleResult, error) {
	if _, err := SpaceSize(opts); err != nil {
		return SampleResult{}, err
	}
	regex, err := CompileRegex(opts.Regex)
	if err != nil {
		return SampleResult{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	var res SampleResult
	completed := forEachCandidate(ctx, opts, func(name string) bool {
		res.Scanned++
		if matches(regex, name) {
			res.Matched++
			if len(res.Samples) < n {
				res.Samples = append(res.Samples, name+opts.Suffix)
			}
		}
		return true
	})
	res.Exhausted = completed
	return res, nil
}

// forEachCandidate calls fn for each candidate prefix in turn; it stops when fn returns false or ctx is canceled.
// It returns true if the traversal completed.
func forEachCandidate(ctx context.Context, opts Options, fn func(string) bool) bool {
	if len(opts.Words) > 0 {
		for i, word := range opts.Words {
			if i%256 == 0 && ctx.Err() != nil {
				return false
			}
			if !fn(word) {
				return false
			}
		}
		return true
	}

	charset, err := Charset(opts.Pattern)
	if err != nil || opts.Length <= 0 {
		return true
	}
	size := len(charset)
	buf := make([]byte, opts.Length)
	idx := make([]int, opts.Length)
	for i := range buf {
		buf[i] = charset[0]
	}

	// odometer-style iteration: avoids recursion and big-integer counters
	for count := 0; ; count++ {
		if count%256 == 0 && ctx.Err() != nil {
			return false
		}
		if !fn(string(buf)) {
			return false
		}
		pos := opts.Length - 1
		for pos >= 0 {
			idx[pos]++
			if idx[pos] < size {
				buf[pos] = charset[idx[pos]]
				break
			}
			idx[pos] = 0
			buf[pos] = charset[0]
			pos--
		}
		if pos < 0 {
			return true
		}
	}
}

func matches(regex *regexp2.Regexp, name string) bool {
	if regex == nil {
		return true
	}
	ok, err := regex.MatchString(name)
	return err == nil && ok
}

// validateRegexComplexity checks regex complexity to prevent potential ReDoS attacks.
func validateRegexComplexity(pattern string) error {
	if len(pattern) > maxRegexLength {
		return fmt.Errorf("regex pattern too long (max %d characters)", maxRegexLength)
	}

	dangerousPatterns := []string{
		"(.*)*",
		"(.+)+",
		"(a+)+",
		"(a*)*",
		"(.{0,})*",
		"(\\w+)*\\w*",
	}
	for _, dangerous := range dangerousPatterns {
		if strings.Contains(pattern, dangerous) {
			return fmt.Errorf("detected potentially dangerous regex pattern: %s", dangerous)
		}
	}

	if strings.Count(pattern, "+")+strings.Count(pattern, "*") > maxQuantifiers {
		return fmt.Errorf("too many quantifiers in regex pattern (max %d)", maxQuantifiers)
	}
	return nil
}

// ReadDictionaryFile reads a dictionary file.
func ReadDictionaryFile(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open dictionary file: %w", err)
	}
	defer file.Close()
	return ParseDictionary(file)
}

// ErrEmptyDictionary indicates the dictionary contains no valid words.
var ErrEmptyDictionary = errors.New("dictionary is empty or contains no valid words")

// ParseDictionary parses dictionary content: one word per line; a leading UTF-8 BOM is dropped; blank lines and lines containing spaces are ignored; words are deduplicated and lowercased.
func ParseDictionary(r io.Reader) ([]string, error) {
	seen := make(map[string]bool)
	var words []string
	scanner := bufio.NewScanner(r)
	first := true
	for scanner.Scan() {
		line := scanner.Text()
		if first {
			// Files saved by some Windows editors start with a UTF-8 BOM.
			line = strings.TrimPrefix(line, "\ufeff")
			first = false
		}
		word := strings.ToLower(strings.TrimSpace(line))
		if word == "" || strings.ContainsAny(word, " \t") || seen[word] {
			continue
		}
		seen[word] = true
		words = append(words, word)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading dictionary: %w", err)
	}
	if len(words) == 0 {
		return nil, ErrEmptyDictionary
	}
	return words, nil
}
