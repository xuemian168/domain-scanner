# Accuracy benchmark

How often does domain-scanner give the right answer, and how long does it take? This page records
three runs of the live end-to-end test from 18 December 2026: one with the old checker (v1.5.1) and
two with v1.6.0.

## Method

**Sample.** For every TLD the test draws 17 names with a fixed random seed:

| Kind | Per TLD | Example | Expected |
|------|---------|---------|----------|
| Well-known brand | 2 | `mozilla.de` | registered |
| 3 letters | 5 | `ziq.cz` | mostly registered |
| 4 letters or digits | 5 | `kk2q.de` | mixed |
| 5 letters | 2 | `abqxf.de` | mostly free |
| 11 letters | 3 | `zvqwlkokbto.de` | free |

Duplicates are removed, so a run has slightly fewer than 17 × TLDs names.

**Ground truth.** Before running the checker, the test asks each TLD's registry RDAP server directly,
one name at a time with retries. Its server list is kept separate from the one in production code.
HTTP 200 means registered, 404 means free. Names the registry would not answer (rate limits, 503) are
counted as *no ground truth* and left out of the scores.

**Checker.** `domain.Check` runs on every name with 12 workers in parallel, exactly as a scan would.

**Scores.** *Free* is the positive class. Intervals are exact (Clopper–Pearson) 95% binomial
confidence intervals; with every answer correct they show how small an error rate the sample can rule out.

- **Wrongly available (FP)**: registered, but reported available. This is the costly mistake.
- **Missed free (FN)**: free, but reported unavailable.
- **Precision** = TP / (TP + FP). **Recall** = TP / (TP + FN).

**Environment.** macOS on a university network whose DNS firewall answers lookups of unknown names
with fake NS/A/MX records. This makes DNS-only evidence unreliable and is part of what the old checker
had to cope with.

## Results

| Run | Checker | TLDs | Names | Scored | Free found (recall) | Registered reported available | Median | p90 | Max | Wall time |
|-----|---------|------|-------|--------|---------------------|-------------------------------|--------|-----|-----|-----------|
| A | v1.5.1 (DNS + WHOIS + TLS) | 9 | 152 | 147 | 56 / 87 = 64.4% (53.4–74.4%) | 0 / 60 (0–6.0%) | 50.7 s | 2 m 29 s | 4 m 54 s | 858 s |
| B | v1.6.0 (RDAP first) | 9 | 152 | 142 | 84 / 84 (95.7–100%) | 0 / 58 (0–6.2%) | 0.3 s | 2.0 s | 1 m 3 s | 90 s |
| C | v1.6.0 (RDAP first) | 8 | 134 | 134 | 77 / 77 (95.3–100%) | 0 / 57 (0–6.3%) | 0.4 s | 3.3 s | 1 m 9 s | 287 s |

Brackets are exact (Clopper–Pearson) 95% confidence intervals. Pooling runs B and C, v1.6.0 found
161 of 161 free names (97.7–100%) and reported 0 of 115 registered names as available (0–3.2%).
These are statements about agreement with RDAP on these samples, not guarantees for every name or TLD.

Runs A and B use seed 1, so they check the same names. Run C uses seed 2 and leaves out `.li`, whose
registry was rate-limiting this network after runs A and B. In runs A and B, `.cz` did not answer for
5 and 10 names respectively, so those names were not scored.

![Recall per TLD, v1.5.1 vs v1.6.0](img/benchmark_recall.png)

*Free names found per TLD on the same seed-1 sample (runs A and B). Labels give the counts; with 3 to 15
free names per TLD, single-TLD percentages are coarse. For `.cz` the scored names differ between runs
because the registry did not answer for some of them.*

![Time to check one domain](img/benchmark_time.png)

*Time to check each domain, log scale. Each dot is one domain; the box spans Q1 to Q3. v1.5.1 is
bimodal: about a quarter of names resolve within 2 s, most wait about 51 s for WHOIS retries and
timeouts. v1.6.0's slow tail (about 1 min) is `.cz` backing off after HTTP 503. Raw times:
[data/check_times.csv](data/check_times.csv).*

### Per TLD

Each cell is TP / FP / TN / FN.

| TLD | A: v1.5.1, seed 1 | B: v1.6.0, seed 1 | C: v1.6.0, seed 2 |
|-----|-------------------|-------------------|-------------------|
| .ai  | 10 / 0 / 7 / 0  | 10 / 0 / 7 / 0  | 9 / 0 / 8 / 0   |
| .com | 6 / 0 / 11 / 0  | 6 / 0 / 11 / 0  | 6 / 0 / 11 / 0  |
| .cx  | **0** / 0 / 1 / **15** | 15 / 0 / 1 / 0 | 14 / 0 / 3 / 0 |
| .cz  | 6 / 0 / 6 / 0   | 3 / 0 / 4 / 0   | 11 / 0 / 6 / 0  |
| .de  | 9 / 0 / 8 / 0   | 9 / 0 / 8 / 0   | 9 / 0 / 7 / 0   |
| .io  | 8 / 0 / 7 / **2** | 10 / 0 / 7 / 0 | 11 / 0 / 6 / 0  |
| .li  | **0** / 0 / 5 / **12** | 12 / 0 / 5 / 0 | not run |
| .net | 9 / 0 / 8 / 0   | 9 / 0 / 8 / 0   | 10 / 0 / 6 / 0  |
| .org | 8 / 0 / 7 / **2** | 10 / 0 / 7 / 0 | 7 / 0 / 10 / 0  |

### What changed

- **`.li` and `.cx`.** The old checker could not find a single free name. SWITCH (`.li`) refuses
  WHOIS queries from automated clients and `whois.nic.cx` times out, so the old checker fell back to
  "not available". RDAP answers both.
- **`.io` and `.org`.** The old checker missed a few free names when WHOIS gave no clear answer.
- **Speed.** Most names are settled by a single RDAP request. The slow tail is `.cz`, whose RDAP
  server returns 503 under parallel load; the checker backs off and retries, which takes up to a
  minute.
- **No false "available" in these samples.** Both checkers are conservative; v1.6.0 also reports a
  registry refusal as an error rather than guessing. With 57 to 60 registered names per run, the
  data still allow a false "available" rate of up to about 6%.

## Limitations

- **Ground truth comes from RDAP**, the same source v1.6.0 asks first. Runs B and C therefore show
  that the checker reads RDAP correctly and falls back safely; they cannot show RDAP itself is right.
  Run A, where the checker did not use RDAP, is the independent comparison.
- **Free is not the same as registrable at the normal price.** RDAP does not flag premium or
  registry-reserved names.
- **Small samples.** 134 to 152 names over 8 or 9 TLDs, and as few as 3 to 15 free names per TLD;
  per-TLD figures in particular are a sanity check, not a census.
- **One network.** Results from other networks, especially for the DNS fallback, may differ.

## Reproduce

Needs network access. Avoid repeating `.li` runs within a few hours: SWITCH rate-limits RDAP.

```bash
go test -tags e2e -run TestAccuracy -v -timeout 60m ./internal/domain
E2E_SEED=2 E2E_TLDS=com,net,org,io,ai,cx,cz,de go test -tags e2e -run TestAccuracy -v -timeout 60m ./internal/domain
```

To reproduce run A, check out `v1.5.1`, copy `internal/domain/accuracy_e2e_test.go` from v1.6.0 into it,
and run the first command. The test prints every name, the per-TLD table and the timing summary.
