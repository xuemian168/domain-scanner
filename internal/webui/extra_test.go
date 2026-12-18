package webui

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestOpenBrowser(t *testing.T) {
	old := startCommand
	defer func() { startCommand = old }()
	var got []string
	startCommand = func(cmd *exec.Cmd) error { got = cmd.Args; return nil }
	if err := OpenBrowser("http://127.0.0.1:1/"); err != nil || len(got) == 0 {
		t.Fatalf("OpenBrowser: %v %v", got, err)
	}
	for goos, bin := range map[string]string{"darwin": "open", "windows": "rundll32", "linux": "xdg-open"} {
		if args := browserCommand(goos, "u").Args; args[0] != bin || args[len(args)-1] != "u" {
			t.Errorf("%s: %v", goos, args)
		}
	}
}

func TestNewRequiresChecker(t *testing.T) {
	if _, err := New(Options{Addr: "127.0.0.1:0"}); err == nil {
		t.Fatal("expected error without checker")
	}
}

func TestListenAndServe(t *testing.T) {
	s, err := New(Options{Addr: "127.0.0.1:0", Version: "v9", Checker: availableA})
	if err != nil {
		t.Fatal(err)
	}
	ln, url, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(url, "#t="+s.token) {
		t.Fatalf("url = %s", url)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()

	base := strings.SplitN(url, "#", 2)[0]
	req, _ := http.NewRequest("GET", base+"api/meta", nil)
	req.Header.Set("X-Token", s.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var m meta
	_ = json.NewDecoder(resp.Body).Decode(&m)
	resp.Body.Close()
	if m.Version != "v9" || m.Defaults.Suffix != ".li" || m.MaxWorkers == 0 {
		t.Fatalf("meta = %+v", m)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve did not stop")
	}
}

func TestListenErrors(t *testing.T) {
	for _, addr := range []string{"nonsense", "127.0.0.1:-1"} {
		s, _ := New(Options{Addr: addr, Checker: availableA})
		if _, _, err := s.Listen(); err == nil {
			t.Errorf("Listen(%q) should fail", addr)
		}
	}
}

func TestExportAndStartErrors(t *testing.T) {
	s, ts := newTestServer(t, availableA)
	if resp := do(t, s, ts, "GET", "/api/scan/export?type=available", ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("export before scan = %d", resp.StatusCode)
	}
	if resp := do(t, s, ts, "GET", "/api/scan/export?type=bogus", ""); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad type = %d", resp.StatusCode)
	}
	if resp := do(t, s, ts, "POST", "/api/scan", `{"config":{"suffix":"bad suffix","workers":1}}`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid config = %d", resp.StatusCode)
	}
	if resp := do(t, s, ts, "POST", "/api/scan", `not json`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad json = %d", resp.StatusCode)
	}
	if resp := do(t, s, ts, "POST", "/api/estimate", `{"config":{"suffix":".com","dictName":"w.txt","workers":1},"dict":"\n"}`); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("empty dict = %d", resp.StatusCode)
	}

	do(t, s, ts, "POST", "/api/scan", smallScan)
	readEvents(t, s, ts, func(ev event) bool { return ev.State == stateDone })
	resp := do(t, s, ts, "GET", "/api/scan/export?type=registered", "")
	body, _ := io.ReadAll(resp.Body)
	if strings.Count(string(body), "\n") != 25 || strings.Contains(string(body), "a.li") {
		t.Fatalf("registered export = %q", body)
	}
}

func TestEventsIdle(t *testing.T) {
	s, ts := newTestServer(t, availableA)
	evs := readEvents(t, s, ts, func(event) bool { return true })
	if evs[0].State != stateIdle {
		t.Fatalf("state = %s", evs[0].State)
	}
}
