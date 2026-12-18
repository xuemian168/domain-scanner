// Package scanner 是与界面无关的扫描引擎：不读 stdin、不写 stdout、不退出进程。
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

// Checker 检查单个域名
type Checker interface {
	Check(domain string) (available bool, signatures []string, err error)
}

// CheckerFunc 让普通函数实现 Checker
type CheckerFunc func(string) (bool, []string, error)

// Check 实现 Checker
func (f CheckerFunc) Check(d string) (bool, []string, error) { return f(d) }

// NetworkChecker 使用 DNS / WHOIS / SSL 的真实检查器
var NetworkChecker Checker = CheckerFunc(domain.Check)

// Result 是单个域名的检查结果
type Result struct {
	Domain     string
	Available  bool
	Signatures []string
	Err        error
}

// Summary 是一次扫描的汇总
type Summary struct {
	Checked    int64
	Available  []string
	Registered []string // 仅当 ShowRegistered 时收集
	Errors     int64
	Canceled   bool
}

// Scan 表示一次扫描任务
type Scan struct {
	cfg       Config
	checker   Checker
	collector *stats.Collector
}

// New 校验配置并创建扫描任务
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

// Config 返回规范化后的配置
func (s *Scan) Config() Config { return s.cfg }

// Collector 返回实时统计收集器
func (s *Scan) Collector() *stats.Collector { return s.collector }

// Run 执行扫描，阻塞直至完成或 ctx 取消。
// onResult 在单个协程中按顺序调用，可为 nil。
func (s *Scan) Run(ctx context.Context, onResult func(Result)) (Summary, error) {
	gen, err := generator.Generate(ctx, s.cfg.generatorOptions())
	if err != nil {
		return Summary{}, err
	}

	// 生成结束后用真实数量修正总数（正则过滤会使上限偏大）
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
		available, sigs, err := s.checker.Check(d)
		s.collector.DecrementActiveWorkers()
		results <- Result{Domain: d, Available: available, Signatures: sigs, Err: err}

		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return
			}
		}
	}
}
