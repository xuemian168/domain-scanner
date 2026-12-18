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

// 任务状态
const (
	stateIdle     = "idle"
	stateRunning  = "running"
	stateStopping = "stopping"
	stateDone     = "done"
	stateStopped  = "stopped"
	stateFailed   = "failed"
)

// Registered 是一个已注册域名及其检测签名
type Registered struct {
	Domain     string   `json:"domain"`
	Signatures []string `json:"signatures"`
}

// job 是一次扫描任务的状态，由 mu 保护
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
}

// jobManager 保证同一时间最多一个运行中的任务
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
}

// cursor 记录某个 SSE 连接已发送到的位置
type cursor struct {
	jobID      string
	available  int
	registered int
}

// event 是推送给前端的增量更新
type event struct {
	JobID      string          `json:"jobId,omitempty"`
	State      string          `json:"state"`
	Error      string          `json:"error,omitempty"`
	Reset      bool            `json:"reset,omitempty"` // true 时前端应清空列表
	Config     *scanner.Config `json:"config,omitempty"`
	Command    string          `json:"command,omitempty"`
	Stats      *stats.Snapshot `json:"stats,omitempty"`
	Errors     int64           `json:"errors"`
	Available  []string        `json:"available"`
	Registered []Registered    `json:"registered"`
}

// update 生成自 cur 以来的增量并推进 cur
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
	cur.available, cur.registered = len(j.available), len(j.registered)
	return ev
}

func (m *jobManager) export(kind string) (string, []string, bool) {
	j := m.get()
	if j == nil {
		return "", nil, false
	}
	j.mu.RLock()
	defer j.mu.RUnlock()
	if kind == "available" {
		return j.cfg.OutputFile(kind), append([]string{}, j.available...), true
	}
	lines := make([]string, len(j.registered))
	for i, r := range j.registered {
		lines[i] = r.Domain
	}
	return j.cfg.OutputFile(kind), lines, true
}
