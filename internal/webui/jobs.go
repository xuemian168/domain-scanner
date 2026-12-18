package webui

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/xuemian168/domain-scanner/internal/scanner"
	"github.com/xuemian168/domain-scanner/internal/stats"
)

var errBusy = errors.New("a scan is already running — stop it first")

// Job states.
const (
	stateIdle     = "idle"
	stateRunning  = "running"
	stateStopping = "stopping"
	stateDone     = "done"
	stateStopped  = "stopped"
	stateFailed   = "failed"
)

// Registered is a registered domain and its detection signatures.
type Registered struct {
	Domain     string   `json:"domain"`
	Signatures []string `json:"signatures"`
}

// Expiring is a registered domain that expires soon or is being deleted.
type Expiring struct {
	Domain  string `json:"domain"`
	Expires string `json:"expires,omitempty"` // YYYY-MM-DD, empty when not published
	Stage   string `json:"stage,omitempty"`   // RDAP deletion stage, empty when none
}

func newExpiring(r scanner.Result) Expiring {
	e := Expiring{Domain: r.Domain, Stage: r.Lifecycle.Stage()}
	if !r.Lifecycle.Expires.IsZero() {
		e.Expires = r.Lifecycle.Expires.Format("2006-01-02")
	}
	return e
}

// job is the state of one scan task, protected by mu.
type job struct {
	id         string
	cfg        scanner.Config
	scan       *scanner.Scan
	cancel     context.CancelFunc
	startedAt  time.Time
	mu         sync.RWMutex
	state      string
	errMsg     string
	errors     int64
	available  []string
	registered []Registered
	expiring   []scanner.Result
}

// jobManager ensures at most one task is running at a time.
type jobManager struct {
	checker scanner.Checker
	mu      sync.Mutex
	seq     int
	current *job
}

func newJobManager(checker scanner.Checker) *jobManager {
	return &jobManager{checker: checker}
}

func (m *jobManager) start(cfg scanner.Config) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.current != nil && m.current.isActive() {
		return "", errBusy
	}
	scan, err := scanner.New(cfg, m.checker)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.seq++
	j := &job{
		id:        strconv.Itoa(m.seq),
		cfg:       scan.Config(),
		scan:      scan,
		cancel:    cancel,
		startedAt: time.Now(),
		state:     stateRunning,
	}
	m.current = j
	go j.run(ctx)
	return j.id, nil
}

func (m *jobManager) stop() {
	m.mu.Lock()
	j := m.current
	m.mu.Unlock()
	if j == nil {
		return
	}
	j.mu.Lock()
	if j.state == stateRunning {
		j.state = stateStopping
	}
	j.mu.Unlock()
	j.cancel()
}

func (m *jobManager) get() *job {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.current
}

func (j *job) isActive() bool {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.state == stateRunning || j.state == stateStopping
}

func (j *job) run(ctx context.Context) {
	defer j.cancel()
	sum, err := j.scan.Run(ctx, j.record)

	j.mu.Lock()
	defer j.mu.Unlock()
	switch {
	case err != nil:
		j.state, j.errMsg = stateFailed, err.Error()
	case sum.Canceled:
		j.state = stateStopped
	default:
		j.state = stateDone
	}
}

func (j *job) record(r scanner.Result) {
	j.mu.Lock()
	defer j.mu.Unlock()
	switch {
	case r.Err != nil:
		j.errors++
	case r.Available:
		j.available = append(j.available, r.Domain)
	case j.cfg.ShowRegistered:
		j.registered = append(j.registered, Registered{Domain: r.Domain, Signatures: r.Signatures})
	}
	if j.cfg.IsExpiring(r, j.startedAt) {
		j.expiring = append(j.expiring, r)
	}
}

// cursor records how far an SSE connection has been sent.
type cursor struct {
	jobID      string
	available  int
	registered int
	expiring   int
}

// event is an incremental update pushed to the frontend.
type event struct {
	JobID      string          `json:"jobId,omitempty"`
	State      string          `json:"state"`
	Error      string          `json:"error,omitempty"`
	Reset      bool            `json:"reset,omitempty"` // when true the frontend should clear its list
	Config     *scanner.Config `json:"config,omitempty"`
	Command    string          `json:"command,omitempty"`
	Stats      *stats.Snapshot `json:"stats,omitempty"`
	Errors     int64           `json:"errors"`
	Available  []string        `json:"available"`
	Registered []Registered    `json:"registered"`
	Expiring   []Expiring      `json:"expiring"`
}

// update builds the increment since cur and advances cur.
func (m *jobManager) update(cur *cursor) event {
	j := m.get()
	if j == nil {
		return event{State: stateIdle}
	}
	ev := event{JobID: j.id}
	if cur.jobID != j.id {
		*cur = cursor{jobID: j.id}
		ev.Reset = true
		cfg := j.cfg
		ev.Config = &cfg
		ev.Command = cfg.Command()
	}
	snap := j.scan.Collector().Snapshot()
	ev.Stats = &snap

	j.mu.RLock()
	defer j.mu.RUnlock()
	ev.State, ev.Error, ev.Errors = j.state, j.errMsg, j.errors
	ev.Available = append([]string{}, j.available[cur.available:]...)
	ev.Registered = append([]Registered{}, j.registered[cur.registered:]...)
	ev.Expiring = make([]Expiring, 0, len(j.expiring)-cur.expiring)
	for _, r := range j.expiring[cur.expiring:] {
		ev.Expiring = append(ev.Expiring, newExpiring(r))
	}
	cur.available, cur.registered, cur.expiring = len(j.available), len(j.registered), len(j.expiring)
	return ev
}

func (m *jobManager) export(kind string) (string, []string, bool) {
	j := m.get()
	if j == nil {
		return "", nil, false
	}
	j.mu.RLock()
	defer j.mu.RUnlock()
	switch kind {
	case "available":
		return j.cfg.OutputFile(kind), append([]string{}, j.available...), true
	case "expiring":
		lines := make([]string, 0, len(j.expiring))
		for _, r := range scanner.SortExpiring(j.expiring) {
			lines = append(lines, scanner.ExpiringLine(r))
		}
		return j.cfg.OutputFile(kind), lines, true
	}
	lines := make([]string, len(j.registered))
	for i, r := range j.registered {
		lines[i] = r.Domain
	}
	return j.cfg.OutputFile(kind), lines, true
}
