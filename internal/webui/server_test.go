package webui

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/xuemian168/domain-scanner/internal/scanner"
)

var availableA = scanner.CheckerFunc(func(d string) (bool, []string, error) {
	return strings.HasPrefix(d, "a"), []string{"WHOIS"}, nil
})

func newTestServer(t *testing.T, chk scanner.Checker) (*Server, *httptest.Server) {
	t.Helper()
	s, err := New(Options{Addr: "127.0.0.1:0", Version: "test", Checker: chk})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	t.Cleanup(s.jobs.stop)
	return s, ts
}

func do(t *testing.T, s *Server, ts *httptest.Server, method, path, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
	req.Header.Set("X-Token", s.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

const smallScan = `{"config":{"length":1,"suffix":"li","pattern":"D","workers":4,"delayMs":0,"showRegistered":true}}`

func TestTokenRequired(t *testing.T) {
	_, ts := newTestServer(t, availableA)
	resp, err := http.Get(ts.URL + "/api/meta")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
	// Static pages need no token.
	resp, err = http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("index status = %d", resp.StatusCode)
	}
}

func TestHostCheck(t *testing.T) {
	s, ts := newTestServer(t, availableA)
	req, _ := http.NewRequest("GET", ts.URL+"/api/meta", nil)
	req.Host = "evil.example:80"
	req.Header.Set("X-Token", s.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestListenRejectsNonLoopback(t *testing.T) {
	s, err := New(Options{Addr: "0.0.0.0:0", Checker: availableA})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Listen(); err == nil {
		t.Fatal("expected error for non-loopback address")
	}
}

func TestEstimate(t *testing.T) {
	s, ts := newTestServer(t, availableA)
	resp := do(t, s, ts, "POST", "/api/estimate",
		`{"config":{"length":3,"suffix":".li","pattern":"D","regex":"^ab","workers":10,"delayMs":1000}}`)
	var est estimateResponse
	if err := json.NewDecoder(resp.Body).Decode(&est); err != nil {
		t.Fatal(err)
	}
	if est.Total != 17576 || est.Matched != 26 || !est.Exhausted || est.Command == "" {
		t.Fatalf("estimate = %+v", est)
	}

	resp = do(t, s, ts, "POST", "/api/estimate", `{"config":{"length":3,"suffix":".li","pattern":"D","regex":"(","workers":10}}`)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid regex status = %d", resp.StatusCode)
	}

	resp = do(t, s, ts, "POST", "/api/estimate", `{"config":{"suffix":".com","dictName":"w.txt","workers":10},"dict":"foo\nbar\n"}`)
	if err := json.NewDecoder(resp.Body).Decode(&est); err != nil || est.Total != 2 {
		t.Fatalf("dict estimate = %+v err=%v", est, err)
	}
}

func readEvents(t *testing.T, s *Server, ts *httptest.Server, until func(event) bool) []event {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.URL+"/api/scan/events?t="+s.token, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var events []event
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line, ok := strings.CutPrefix(sc.Text(), "data: ")
		if !ok {
			continue
		}
		var ev event
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatal(err)
		}
		events = append(events, ev)
		if until(ev) {
			return events
		}
	}
	t.Fatalf("stream ended before condition; events=%d", len(events))
	return nil
}

func TestScanLifecycle(t *testing.T) {
	s, ts := newTestServer(t, availableA)
	if resp := do(t, s, ts, "POST", "/api/scan", smallScan); resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("start status = %d: %s", resp.StatusCode, body)
	}

	events := readEvents(t, s, ts, func(ev event) bool { return ev.State == stateDone })
	if !events[0].Reset || events[0].Config == nil {
		t.Fatal("first event must reset and carry config")
	}
	var available, registered int
	for _, ev := range events {
		available += len(ev.Available)
		registered += len(ev.Registered)
	}
	if available != 1 || registered != 25 {
		t.Fatalf("available=%d registered=%d", available, registered)
	}

	resp := do(t, s, ts, "GET", "/api/scan/export?type=available", "")
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "a.li\n" || !strings.Contains(resp.Header.Get("Content-Disposition"), "available_domains_D_1_li.txt") {
		t.Fatalf("export = %q (%s)", body, resp.Header.Get("Content-Disposition"))
	}
}

func TestSingleJobAndStop(t *testing.T) {
	block := make(chan struct{})
	slow := scanner.CheckerFunc(func(string) (bool, []string, error) {
		<-block
		return false, nil, nil
	})
	s, ts := newTestServer(t, slow)
	defer close(block)

	if resp := do(t, s, ts, "POST", "/api/scan", smallScan); resp.StatusCode != http.StatusAccepted {
		t.Fatalf("start status = %d", resp.StatusCode)
	}
	if resp := do(t, s, ts, "POST", "/api/scan", smallScan); resp.StatusCode != http.StatusConflict {
		t.Fatalf("second start status = %d, want 409", resp.StatusCode)
	}
	if resp := do(t, s, ts, "POST", "/api/scan/stop", ""); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("stop status = %d", resp.StatusCode)
	}
	if st := s.jobs.get().state; st != stateStopping && st != stateStopped {
		t.Fatalf("state = %s", st)
	}
}
