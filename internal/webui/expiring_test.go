package webui

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xuemian168/domain-scanner/internal/domain"
)

// webExpiring: "p.li" is pending delete, "s.li" expires 2000-01-02, the rest
// are registered with nothing published.
type webExpiring struct{}

func (webExpiring) Check(d string) (bool, []string, error) {
	a, s, _, err := webExpiring{}.CheckLifecycle(d)
	return a, s, err
}

func (webExpiring) CheckLifecycle(d string) (bool, []string, domain.Lifecycle, error) {
	switch d {
	case "p.li":
		return false, []string{"RDAP"}, domain.Lifecycle{Status: []string{"pending delete"}}, nil
	case "s.li":
		return false, []string{"RDAP"}, domain.Lifecycle{Expires: time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)}, nil
	}
	return false, []string{"RDAP"}, domain.Lifecycle{}, nil
}

func TestScanExpiring(t *testing.T) {
	s, ts := newTestServer(t, webExpiring{})
	body := `{"config":{"length":1,"suffix":"li","pattern":"D","workers":4,"delayMs":0,"expiringDays":30}}`
	if resp := do(t, s, ts, "POST", "/api/scan", body); resp.StatusCode != http.StatusAccepted {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("start status = %d: %s", resp.StatusCode, b)
	}
	events := readEvents(t, s, ts, func(ev event) bool { return ev.State == stateDone })
	got := map[string]Expiring{}
	for _, ev := range events {
		for _, e := range ev.Expiring {
			got[e.Domain] = e
		}
	}
	if len(got) != 2 || got["p.li"].Stage != "pending delete" || got["s.li"].Expires != "2000-01-02" {
		t.Fatalf("expiring = %+v", got)
	}

	resp := do(t, s, ts, "GET", "/api/scan/export?type=expiring", "")
	b, _ := io.ReadAll(resp.Body)
	if string(b) != "p.li\t-\tpending delete\ns.li\t2000-01-02\t-\n" ||
		!strings.Contains(resp.Header.Get("Content-Disposition"), "expiring_domains_D_1_li.txt") {
		t.Fatalf("export = %q (%s)", b, resp.Header.Get("Content-Disposition"))
	}
}
