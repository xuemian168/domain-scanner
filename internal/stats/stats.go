package stats

import (
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/term"
)

// Collector 实时统计收集器
type Collector struct {
	totalDomains   int64
	processedCount int64
	availableCount int64
	activeWorkers  int64
	totalWorkers   int
	startTime      time.Time
}

// NewCollector 创建新的统计收集器
func NewCollector(totalDomains int64, totalWorkers int) *Collector {
	return &Collector{
		totalDomains: totalDomains,
		totalWorkers: totalWorkers,
		startTime:    time.Now(),
	}
}

// IncrementProcessed 增加已处理计数
func (c *Collector) IncrementProcessed() {
	atomic.AddInt64(&c.processedCount, 1)
}

// IncrementAvailable 增加可用域名计数
func (c *Collector) IncrementAvailable() {
	atomic.AddInt64(&c.availableCount, 1)
}

// IncrementActiveWorkers 增加活跃 Worker 计数
func (c *Collector) IncrementActiveWorkers() {
	atomic.AddInt64(&c.activeWorkers, 1)
}

// DecrementActiveWorkers 减少活跃 Worker 计数
func (c *Collector) DecrementActiveWorkers() {
	atomic.AddInt64(&c.activeWorkers, -1)
}

// GetProcessedCount 获取已处理数量
func (c *Collector) GetProcessedCount() int64 {
	return atomic.LoadInt64(&c.processedCount)
}

// GetAvailableCount 获取可用域名数量
func (c *Collector) GetAvailableCount() int64 {
	return atomic.LoadInt64(&c.availableCount)
}

// GetActiveWorkers 获取活跃 Worker 数量
func (c *Collector) GetActiveWorkers() int64 {
	return atomic.LoadInt64(&c.activeWorkers)
}

// GetTotalWorkers 获取总 Worker 数量
func (c *Collector) GetTotalWorkers() int {
	return c.totalWorkers
}

// GetTotalDomains 获取总域名数量
func (c *Collector) GetTotalDomains() int64 {
	return atomic.LoadInt64(&c.totalDomains)
}

// CalculateQPS 计算每秒处理速率
func (c *Collector) CalculateQPS() float64 {
	elapsed := time.Since(c.startTime).Seconds()
	if elapsed < 1 {
		return 0
	}
	processed := atomic.LoadInt64(&c.processedCount)
	return float64(processed) / elapsed
}

// CalculateETA 计算预估剩余时间
func (c *Collector) CalculateETA() time.Duration {
	qps := c.CalculateQPS()
	if qps < 0.001 {
		return 0
	}
	processed := atomic.LoadInt64(&c.processedCount)
	remaining := c.GetTotalDomains() - processed
	if remaining <= 0 {
		return 0
	}
	return time.Duration(float64(remaining)/qps) * time.Second
}

// GetProgress 获取进度百分比
func (c *Collector) GetProgress() float64 {
	total := c.GetTotalDomains()
	if total == 0 {
		return 0
	}
	processed := atomic.LoadInt64(&c.processedCount)
	return float64(processed) / float64(total) * 100
}

// SetTotalDomains 在生成结束后用实际数量修正总数（正则过滤会使预估偏大）
func (c *Collector) SetTotalDomains(total int64) {
	atomic.StoreInt64(&c.totalDomains, total)
}

// Snapshot 是某一时刻的统计快照，便于序列化给 UI
type Snapshot struct {
	Total         int64   `json:"total"`
	Processed     int64   `json:"processed"`
	Available     int64   `json:"available"`
	ActiveWorkers int64   `json:"activeWorkers"`
	TotalWorkers  int     `json:"totalWorkers"`
	Progress      float64 `json:"progress"`
	QPS           float64 `json:"qps"`
	ETASeconds    float64 `json:"etaSeconds"`
	ElapsedSecs   float64 `json:"elapsedSeconds"`
}

// Snapshot 返回当前统计快照
func (c *Collector) Snapshot() Snapshot {
	return Snapshot{
		Total:         c.GetTotalDomains(),
		Processed:     c.GetProcessedCount(),
		Available:     c.GetAvailableCount(),
		ActiveWorkers: c.GetActiveWorkers(),
		TotalWorkers:  c.totalWorkers,
		Progress:      c.GetProgress(),
		QPS:           c.CalculateQPS(),
		ETASeconds:    c.CalculateETA().Seconds(),
		ElapsedSecs:   time.Since(c.startTime).Seconds(),
	}
}

// IsTerminal 检测是否为终端环境
func IsTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}
