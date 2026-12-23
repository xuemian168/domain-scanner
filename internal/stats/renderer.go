package stats

import (
	"fmt"
	"strings"
	"time"
)

// StatusRenderer renders the status bar.
type StatusRenderer struct {
	collector   *Collector
	stopChan    chan struct{}
	doneChan    chan struct{}
	isTTY       bool
	lastLineLen int
}

// NewStatusRenderer creates a StatusRenderer.
func NewStatusRenderer(collector *Collector) *StatusRenderer {
	return &StatusRenderer{
		collector: collector,
		stopChan:  make(chan struct{}),
		doneChan:  make(chan struct{}),
		isTTY:     IsTerminal(),
	}
}

// Start begins updating the status bar.
func (r *StatusRenderer) Start() {
	go r.renderLoop()
}

// Stop stops updating the status bar.
func (r *StatusRenderer) Stop() {
	close(r.stopChan)
	<-r.doneChan
	// clear the status bar
	if r.isTTY {
		r.clearLine()
	}
}

// IsTTY reports whether output is a terminal.
func (r *StatusRenderer) IsTTY() bool {
	return r.isTTY
}

// renderLoop is the render loop.
func (r *StatusRenderer) renderLoop() {
	defer close(r.doneChan)

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.stopChan:
			return
		case <-ticker.C:
			r.render()
		}
	}
}

// render renders the status bar once.
func (r *StatusRenderer) render() {
	if !r.isTTY {
		return
	}

	r.renderProgress()
}

// renderProgress renders the progress-bar format.
func (r *StatusRenderer) renderProgress() {
	processed := r.collector.GetProcessedCount()
	available := r.collector.GetAvailableCount()
	active := r.collector.GetActiveWorkers()
	progress := r.collector.GetProgress()
	qps := r.collector.CalculateQPS()
	eta := r.collector.ETASeconds()
	total := r.collector.GetTotalDomains()
	totalWorkers := r.collector.GetTotalWorkers()

	// build the progress bar
	barWidth := 20
	filled := int(progress / 100 * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("=", filled) + strings.Repeat("-", barWidth-filled)

	// format the ETA
	etaStr := formatDuration(eta)

	// build the status line
	status := fmt.Sprintf(
		"\r[%s] %.1f%% | Workers: %d/%d | QPS: %.1f | ETA: %s | Found: %d | %d/%d",
		bar,
		progress,
		active,
		totalWorkers,
		qps,
		etaStr,
		available,
		processed,
		total,
	)

	// clear the old content and print the new status
	r.clearLine()
	fmt.Print(status)
	r.lastLineLen = len(status)
}

// clearLine clears the current line.
func (r *StatusRenderer) clearLine() {
	if r.lastLineLen > 0 {
		fmt.Printf("\r%s\r", strings.Repeat(" ", r.lastLineLen))
	}
}

// formatDuration formats a duration in seconds for display. Durations of a
// year or more are shown in years.
func formatDuration(sec float64) string {
	if sec <= 0 {
		return "--:--"
	}
	if sec >= secondsPerYear {
		return fmt.Sprintf("%.0fy", sec/secondsPerYear)
	}
	d := time.Duration(sec) * time.Second
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh%02dm%02ds", hours, minutes, seconds)
	}
	if minutes > 0 {
		return fmt.Sprintf("%dm%02ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

// secondsPerYear is a 365-day year.
const secondsPerYear = 365 * 24 * 3600
