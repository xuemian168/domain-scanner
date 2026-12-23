package stats

import (
	"math"
	"os"
	"testing"
	"time"
)

func TestCollector(t *testing.T) {
	c := NewCollector(10, 4)
	for i := 0; i < 4; i++ {
		c.IncrementProcessed()
	}
	c.IncrementAvailable()
	c.IncrementActiveWorkers()
	c.IncrementActiveWorkers()
	c.DecrementActiveWorkers()

	if c.GetProcessedCount() != 4 || c.GetAvailableCount() != 1 || c.GetActiveWorkers() != 1 {
		t.Fatalf("counts: %d %d %d", c.GetProcessedCount(), c.GetAvailableCount(), c.GetActiveWorkers())
	}
	if c.GetTotalWorkers() != 4 || c.GetTotalDomains() != 10 {
		t.Fatal("totals")
	}
	if p := c.GetProgress(); p != 40 {
		t.Fatalf("progress = %v", p)
	}
	// Under one second, QPS and ETA are both zero.
	if c.CalculateQPS() != 0 || c.ETASeconds() != 0 {
		t.Fatal("expected zero QPS/ETA before 1s")
	}

	c.startTime = time.Now().Add(-2 * time.Second)
	if qps := c.CalculateQPS(); qps < 1.9 || qps > 2.1 {
		t.Fatalf("qps = %v", qps)
	}
	if eta := c.ETASeconds(); eta < 2 || eta > 4 {
		t.Fatalf("eta = %v", eta)
	}

	c.SetTotalDomains(4)
	if c.ETASeconds() != 0 || c.GetProgress() != 100 {
		t.Fatal("finished scan should have zero ETA and 100% progress")
	}
	s := c.Snapshot()
	if s.Total != 4 || s.Processed != 4 || s.Available != 1 || s.TotalWorkers != 4 || s.ElapsedSecs < 2 {
		t.Fatalf("snapshot = %+v", s)
	}
	if NewCollector(0, 1).GetProgress() != 0 {
		t.Fatal("zero total")
	}
}

func TestFormatDuration(t *testing.T) {
	tests := map[float64]string{
		0:                    "--:--",
		45:                   "45s",
		3*60 + 5:             "3m05s",
		2*3600 + 4*60:        "2h04m00s",
		400 * secondsPerYear: "400y", // beyond time.Duration's range
	}
	for sec, want := range tests {
		if got := formatDuration(sec); got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", sec, got, want)
		}
	}
}

func TestRenderer(t *testing.T) {
	devnull, _ := os.Open(os.DevNull)
	old := os.Stdout
	os.Stdout = devnull
	defer func() { os.Stdout = old; devnull.Close() }()

	c := NewCollector(100, 2)
	c.IncrementProcessed()
	r := NewStatusRenderer(c)
	if r.IsTTY() {
		t.Skip("stdout is a terminal")
	}
	r.Start()
	r.Stop()

	// Force the terminal rendering path.
	r = &StatusRenderer{collector: c, isTTY: true}
	r.render()
	if r.lastLineLen == 0 {
		t.Fatal("render produced no output")
	}
	r.clearLine()
	if IsTerminal() {
		t.Fatal("stdout redirected to /dev/null should not be a terminal")
	}
}

// Early in a huge scan the remaining count divided by a small QPS is far
// beyond what time.Duration can hold; the ETA used to wrap around.
// The snapshot (web UI) and the status line keep the real value.
func TestETASecondsHugeScan(t *testing.T) {
	c := NewCollector(1<<50, 4)
	c.startTime = time.Now().Add(-2 * time.Second)
	for i := 0; i < 4; i++ {
		c.IncrementProcessed()
	}
	if got, max := c.Snapshot().ETASeconds, time.Duration(math.MaxInt64).Seconds(); got <= max {
		t.Fatalf("ETASeconds = %v, want beyond the time.Duration range %v", got, max)
	}
}
