// Package stats collects and renders real-time scan statistics.
package stats

import (
	"math"
	"os"
	"sync/atomic"
	"time"

	"golang.org/x/term"
)

// Collector tracks real-time scan statistics.
type Collector struct {
	totalDomains   int64
	processedCount int64
	availableCount int64
	activeWorkers  int64
	totalWorkers   int
	startTime      time.Time
}

// NewCollector creates a new Collector.
func NewCollector(totalDomains int64, totalWorkers int) *Collector {
	return &Collector{
		totalDomains: totalDomains,
		totalWorkers: totalWorkers,
		startTime:    time.Now(),
	}
}

// IncrementProcessed increments the processed count.
func (c *Collector) IncrementProcessed() {
	atomic.AddInt64(&c.processedCount, 1)
}

// IncrementAvailable increments the available domain count.
func (c *Collector) IncrementAvailable() {
	atomic.AddInt64(&c.availableCount, 1)
}

// IncrementActiveWorkers increments the active worker count.
func (c *Collector) IncrementActiveWorkers() {
	atomic.AddInt64(&c.activeWorkers, 1)
}

// DecrementActiveWorkers decrements the active worker count.
func (c *Collector) DecrementActiveWorkers() {
	atomic.AddInt64(&c.activeWorkers, -1)
}

// GetProcessedCount returns the number of processed domains.
func (c *Collector) GetProcessedCount() int64 {
	return atomic.LoadInt64(&c.processedCount)
}

// GetAvailableCount returns the number of available domains.
func (c *Collector) GetAvailableCount() int64 {
	return atomic.LoadInt64(&c.availableCount)
}

// GetActiveWorkers returns the number of active workers.
func (c *Collector) GetActiveWorkers() int64 {
	return atomic.LoadInt64(&c.activeWorkers)
}

// GetTotalWorkers returns the total number of workers.
func (c *Collector) GetTotalWorkers() int {
	return c.totalWorkers
}

// GetTotalDomains returns the total number of domains.
func (c *Collector) GetTotalDomains() int64 {
	return atomic.LoadInt64(&c.totalDomains)
}

// CalculateQPS returns the processing rate in queries per second.
func (c *Collector) CalculateQPS() float64 {
	elapsed := time.Since(c.startTime).Seconds()
	if elapsed < 1 {
		return 0
	}
	processed := atomic.LoadInt64(&c.processedCount)
	return float64(processed) / elapsed
}

// CalculateETA returns the estimated remaining time.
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
	// Saturate instead of overflowing time.Duration when remaining/qps is huge.
	secs := float64(remaining) / qps
	if secs >= time.Duration(math.MaxInt64).Seconds() {
		return time.Duration(math.MaxInt64)
	}
	return time.Duration(secs) * time.Second
}

// GetProgress returns the progress as a percentage.
func (c *Collector) GetProgress() float64 {
	total := c.GetTotalDomains()
	if total == 0 {
		return 0
	}
	processed := atomic.LoadInt64(&c.processedCount)
	return float64(processed) / float64(total) * 100
}

// SetTotalDomains corrects the total with the actual count once generation ends (regex filtering makes the estimate too high).
func (c *Collector) SetTotalDomains(total int64) {
	atomic.StoreInt64(&c.totalDomains, total)
}

// Snapshot is a point-in-time copy of the statistics, suitable for serializing to the UI.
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

// Snapshot returns the current statistics snapshot.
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

// IsTerminal reports whether stdout is a terminal.
func IsTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}
