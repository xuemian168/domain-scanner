//go:build e2e

// Accuracy test against live registries. It compares Check with RDAP, which is
// the registry's authoritative answer (HTTP 200 = registered, 404 = not registered).
//
//	go test -tags e2e -run TestAccuracy -v -timeout 30m ./internal/domain
//
// E2E_SEED changes the random sample; E2E_TLDS limits TLDs (comma separated).
package domain

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// truthServers maps a TLD to its registry RDAP base URL.
var truthServers = map[string]string{
	"com": "https://rdap.verisign.com/com/v1/",
	"net": "https://rdap.verisign.com/net/v1/",
	"org": "https://rdap.publicinterestregistry.org/rdap/",
	"io":  "https://rdap.identitydigital.services/rdap/",
	"ai":  "https://rdap.identitydigital.services/rdap/",
	"li":  "https://rdap.nic.ch/",
	"cx":  "https://rdap.nic.cx/",
	"cz":  "https://rdap.nic.cz/",
	"de":  "https://rdap.denic.de/",
}

type truth int

const (
	truthUnknown truth = iota
	truthRegistered
	truthFree
)

func groundTruth(ctx context.Context, client *http.Client, domain string) (truth, error) {
	tld := domain[strings.LastIndex(domain, ".")+1:]
	base, ok := truthServers[tld]
	if !ok {
		return truthUnknown, fmt.Errorf("no RDAP server for .%s", tld)
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"domain/"+domain, nil)
		req.Header.Set("Accept", "application/rdap+json")
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			switch resp.StatusCode {
			case http.StatusOK:
				return truthRegistered, nil
			case http.StatusNotFound:
				return truthFree, nil
			}
			err = fmt.Errorf("RDAP status %d", resp.StatusCode)
		}
		if attempt == 3 {
			return truthUnknown, err
		}
		time.Sleep(time.Duration(attempt+1) * 2 * time.Second)
	}
	return truthUnknown, nil
}

func randomName(r *rand.Rand, charset string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[r.IntN(len(charset))]
	}
	return string(b)
}

// sample builds a mix of names per TLD: well-known brands, short names near
// the registered/free boundary, and long random names that are almost
// certainly free.
func sample(tlds []string, seed uint64) []string {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	const letters = "abcdefghijklmnopqrstuvwxyz"
	const alnum = letters + "0123456789"
	brands := []string{"google", "wikipedia", "github", "mozilla", "spiegel", "seznam"}
	var out []string
	for _, tld := range tlds {
		for i := 0; i < 2; i++ {
			out = append(out, brands[r.IntN(len(brands))]+"."+tld)
		}
		for i := 0; i < 5; i++ {
			out = append(out, randomName(r, letters, 3)+"."+tld)
		}
		for i := 0; i < 5; i++ {
			out = append(out, randomName(r, alnum, 4)+"."+tld)
		}
		for i := 0; i < 2; i++ {
			out = append(out, randomName(r, letters, 5)+"."+tld)
		}
		for i := 0; i < 3; i++ {
			out = append(out, randomName(r, letters, 11)+"."+tld)
		}
	}
	// Dedupe.
	seen := map[string]bool{}
	uniq := out[:0]
	for _, d := range out {
		if !seen[d] {
			seen[d] = true
			uniq = append(uniq, d)
		}
	}
	return uniq
}

type outcome struct {
	domain    string
	truth     truth
	available bool
	sigs      []string
	err       error
	elapsed   time.Duration
}

func TestAccuracy(t *testing.T) {
	seed := uint64(1)
	if s := os.Getenv("E2E_SEED"); s != "" {
		v, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			t.Fatalf("bad E2E_SEED: %v", err)
		}
		seed = v
	}
	tlds := []string{"com", "net", "org", "io", "ai", "li", "cx", "cz", "de"}
	if s := os.Getenv("E2E_TLDS"); s != "" {
		tlds = strings.Split(s, ",")
	}
	domains := sample(tlds, seed)
	t.Logf("seed=%d domains=%d tlds=%v", seed, len(domains), tlds)

	ctx := context.Background()
	client := &http.Client{Timeout: 15 * time.Second}

	// Ground truth first, one request at a time, so registries do not throttle it.
	truths := make([]truth, len(domains))
	for i, d := range domains {
		tr, err := groundTruth(ctx, client, d)
		if err != nil {
			t.Logf("RDAP %s: %v", d, err)
		}
		truths[i] = tr
	}

	results := make([]outcome, len(domains))
	sem := make(chan struct{}, 12)
	var wg sync.WaitGroup
	var done int32
	for i, d := range domains {
		wg.Add(1)
		go func(i int, d string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			start := time.Now()
			avail, sigs, err := Check(d)
			results[i] = outcome{d, truths[i], avail, sigs, err, time.Since(start)}
			fmt.Fprintf(os.Stderr, "[%3d/%d] %-20s rdap=%d available=%-5v %5.1fs sigs=%v err=%v\n",
				atomic.AddInt32(&done, 1), len(domains), d, truths[i], avail, time.Since(start).Seconds(), sigs, err)
		}(i, d)
	}
	wg.Wait()

	report(t, results)
}

func report(t *testing.T, results []outcome) {
	type counts struct{ tp, fp, tn, fn, unknown, errs int }
	byTLD := map[string]*counts{}
	var all counts
	var durs []time.Duration
	var mismatches []string

	for _, r := range results {
		tld := r.domain[strings.LastIndex(r.domain, ".")+1:]
		c := byTLD[tld]
		if c == nil {
			c = &counts{}
			byTLD[tld] = c
		}
		durs = append(durs, r.elapsed)
		inc := func(f func(*counts)) { f(c); f(&all) }
		switch {
		case r.truth == truthUnknown:
			inc(func(c *counts) { c.unknown++ })
			continue
		case r.err != nil:
			inc(func(c *counts) { c.errs++ })
		}
		switch {
		case r.available && r.truth == truthFree:
			inc(func(c *counts) { c.tp++ })
		case r.available && r.truth == truthRegistered:
			inc(func(c *counts) { c.fp++ })
			mismatches = append(mismatches, fmt.Sprintf("FALSE AVAILABLE  %-22s sigs=%v err=%v", r.domain, r.sigs, r.err))
		case !r.available && r.truth == truthRegistered:
			inc(func(c *counts) { c.tn++ })
		default:
			inc(func(c *counts) { c.fn++ })
			mismatches = append(mismatches, fmt.Sprintf("MISSED FREE      %-22s sigs=%v err=%v (%.1fs)", r.domain, r.sigs, r.err, r.elapsed.Seconds()))
		}
	}

	pct := func(a, b int) string {
		if b == 0 {
			return "  n/a"
		}
		return fmt.Sprintf("%5.1f%%", 100*float64(a)/float64(b))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n%-5s %4s %4s %4s %4s %4s  %9s %7s %8s\n", "TLD", "TP", "FP", "TN", "FN", "?", "precision", "recall", "accuracy")
	tlds := make([]string, 0, len(byTLD))
	for k := range byTLD {
		tlds = append(tlds, k)
	}
	sort.Strings(tlds)
	row := func(name string, c *counts) {
		n := c.tp + c.fp + c.tn + c.fn
		fmt.Fprintf(&b, "%-5s %4d %4d %4d %4d %4d  %9s %7s %8s\n", name, c.tp, c.fp, c.tn, c.fn, c.unknown,
			pct(c.tp, c.tp+c.fp), pct(c.tp, c.tp+c.fn), pct(c.tp+c.tn, n))
	}
	for _, k := range tlds {
		row("."+k, byTLD[k])
	}
	row("ALL", &all)

	sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
	q := func(p float64) time.Duration { return durs[int(p*float64(len(durs)-1))].Round(100 * time.Millisecond) }
	fmt.Fprintf(&b, "\ncheck time: p50=%v p90=%v max=%v   errors=%d\n", q(.5), q(.9), q(1), all.errs)
	fmt.Fprintf(&b, "TP = correctly reported available, FP = reported available but registered (worst case),\n")
	fmt.Fprintf(&b, "FN = free per RDAP but reported unavailable, ? = RDAP had no answer\n")
	sort.Strings(mismatches)
	for _, m := range mismatches {
		fmt.Fprintln(&b, "  "+m)
	}
	t.Log(b.String())

	if all.fp > 0 {
		t.Errorf("%d registered domains were reported as available", all.fp)
	}
}
