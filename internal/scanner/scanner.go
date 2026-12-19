// Package scanner is a UI-independent scan engine: it does not read stdin, write stdout or exit the process.
package scanner

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xuemian168/domain-scanner/internal/domain"
	"github.com/xuemian168/domain-scanner/internal/generator"
	"github.com/xuemian168/domain-scanner/internal/stats"
)

// Checker checks a single domain.
type Checker interface {
	Check(domain string) (available bool, signatures []string, err error)
}

// CheckerFunc lets an ordinary function implement Checker.
type CheckerFunc func(string) (bool, []string, error)

// Check implements Checker.
func (f CheckerFunc) Check(d string) (bool, []string, error) { return f(d) }

// LifecycleChecker is a Checker that also reports a registered domain's
// expiry, as published by the registry. Scans that list expiring domains use
// it when the checker implements it.
type LifecycleChecker interface {
	CheckLifecycle(domain string) (available bool, signatures []string, life domain.Lifecycle, err error)
}

type networkChecker struct{}

func (networkChecker) Check(d string) (bool, []string, error) { return domain.Check(d) }

func (networkChecker) CheckLifecycle(d string) (bool, []string, domain.Lifecycle, error) {
	return domain.CheckLifecycle(d)
}

// NetworkChecker is the real Checker: RDAP first, then DNS, WHOIS and SSL.
var NetworkChecker Checker = networkChecker{}

type rdapChecker struct{}

func (c rdapChecker) Check(d string) (bool, []string, error) {
	available, sigs, _, err := c.CheckLifecycle(d)
	return available, sigs, err
}

func (rdapChecker) CheckLifecycle(d string) (bool, []string, domain.Lifecycle, error) {
	available, life, err := domain.LookupRDAP(d)
	if err != nil || available {
		return available, nil, life, err
	}
	return false, []string{"RDAP"}, life, nil
}

// RDAPChecker asks only the registry's RDAP server. Use it where a wrong
// "available" costs more than an unanswered name, or to stay within a
// registry's rate limits: it never falls back to DNS, WHOIS or TLS.
var RDAPChecker Checker = rdapChecker{}

// Result is the check result for a single domain.
type Result struct {
	Domain     string
	Available  bool
	Signatures []string
	Lifecycle  domain.Lifecycle // filled only by a LifecycleChecker
	Err        error
}

// Summary is the aggregate result of a scan.
type Summary struct {
	Checked    int64
	Available  []string
	Registered []string // collected only when ShowRegistered is set
	Expiring   []Result // collected only when ExpiringDays is set, see Config.IsExpiring
	Errors     int64
	Canceled   bool
}

// Scan represents one scan task.
type Scan struct {
	cfg       Config
	checker   Checker
	collector *stats.Collector
}

// New validates the configuration and creates a scan task.
func New(cfg Config, checker Checker) (*Scan, error) {
	cfg = cfg.Normalized()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if checker == nil {
		return nil, fmt.Errorf("checker is required")
	}
	est := EstimateScan(cfg)
	return &Scan{
		cfg:       cfg,
		checker:   checker,
		collector: stats.NewCollector(est.Total, cfg.Workers),
	}, nil
}

// Config returns the normalized configuration.
func (s *Scan) Config() Config { return s.cfg }

// Collector returns the real-time statistics collector.
func (s *Scan) Collector() *stats.Collector { return s.collector }

// Run executes the scan and blocks until it finishes or ctx is canceled.
// onResult is called sequentially from a single goroutine and may be nil.
func (s *Scan) Run(ctx context.Context, onResult func(Result)) (Summary, error) {
	gen, err := generator.Generate(ctx, s.cfg.generatorOptions())
	if err != nil {
		return Summary{}, err
	}

	// after generation ends, correct the total with the actual count (regex filtering makes the upper bound too high)
	go func() {
		<-gen.Done
		if ctx.Err() == nil {
			s.collector.SetTotalDomains(atomic.LoadInt64(gen.Generated))
		}
	}()

	results := make(chan Result, s.cfg.Workers*2)
	var wg sync.WaitGroup
	delay := time.Duration(s.cfg.DelayMs) * time.Millisecond
	for i := 0; i < s.cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.work(ctx, gen.Domains, results, delay)
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	var sum Summary
	now := time.Now()
	for r := range results {
		s.collector.IncrementProcessed()
		sum.Checked++
		switch {
		case r.Err != nil:
			sum.Errors++
		case r.Available:
			s.collector.IncrementAvailable()
			sum.Available = append(sum.Available, r.Domain)
		case s.cfg.ShowRegistered:
			sum.Registered = append(sum.Registered, r.Domain)
		}
		if s.cfg.IsExpiring(r, now) {
			sum.Expiring = append(sum.Expiring, r)
		}
		if onResult != nil {
			onResult(r)
		}
	}
	sum.Canceled = ctx.Err() != nil
	return sum, nil
}

func (s *Scan) work(ctx context.Context, jobs <-chan string, results chan<- Result, delay time.Duration) {
	for d := range jobs {
		if ctx.Err() != nil {
			return
		}
		s.collector.IncrementActiveWorkers()
		r := s.check(d)
		s.collector.DecrementActiveWorkers()
		results <- r

		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return
			}
		}
	}
}

// check asks for the lifecycle too when expiring domains are listed and the
// checker can report it.
func (s *Scan) check(d string) Result {
	if lc, ok := s.checker.(LifecycleChecker); ok && s.cfg.ExpiringDays > 0 {
		available, sigs, life, err := lc.CheckLifecycle(d)
		return Result{Domain: d, Available: available, Signatures: sigs, Lifecycle: life, Err: err}
	}
	available, sigs, err := s.checker.Check(d)
	return Result{Domain: d, Available: available, Signatures: sigs, Err: err}
}
