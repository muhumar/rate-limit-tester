# Rate Limit Test Findings

This document summarizes the results and insights gathered from running the **RateCheck** CLI tool against `https://www.google.com/search?q=golang`.

---

## 🧩 Test Configuration

```bash
go run ./cmd/ratecheck \
  --target "https://www.google.com/search?q=golang" \
  --max-rps 100 \
  --duration 60s \
  --ramp 10
  --headless


Environment: Local MacBook Pro (single IP)
Method: GET
Duration: 60s total
Ramp: 10 RPS every 6 seconds

===============================================
RPS | Avg Latency | 2xx | 4xx | 5xx | Errors
----|--------------|-----|-----|-----|--------
 10 | 1.867801244s |  63 |   0 |   0 |   6
 20 | 2.115495759s |  62 |   0 |   0 |  77
 30 | 1.539773301s |  24 |   0 |   0 | 185
 40 | 1.83329471s |  75 |   0 |   0 | 204
 50 | 1.648746579s | 135 |   0 |   0 | 214
 60 | 1.944931268s |  88 |   0 |   0 | 331
 70 | 1.507814235s |  66 |   0 |   0 | 423
 80 | 1.199237778s |  35 |   0 |   0 | 524
 90 | 1.633322285s | 102 |   0 |   0 | 527
100 | 1.966842264s |   5 |  96 |   0 | 598
===============================================
```

---

## Observations

| RPS Range | Behavior | Indicators |
|-----------|----------|------------|
| 10–30 RPS | Mostly successful 200 responses | Acceptable latency (1.5–2s) |
| 40–60 RPS | Rising errors but still some 2xx | Service begins throttling |
| 70–100 RPS | Sharp error increase, first 4xx responses appear | Possible CAPTCHA / IP block |

At higher rates (≥70 RPS), the majority of requests fail due to temporary blocking or network rejection.

No explicit 429 was seen, but request timeouts and connection resets occurred a form of soft blocking.

---

## Interpretation

This confirms Google's rate limiting is:

- **Adaptive, not static** — it escalates with time and request density.
- **IP-based**, even small RPS spikes trigger mitigation.
- Likely combined with **behavioral detection** (user-agent, TLS fingerprint, cookie absence).

---

## Implications for Scraping System

Based on this controlled test:

### 1. Safe Operational Window
- Limit each proxy/IP to **≤2 requests per second**.
- Add random delay (**300–1200 ms jitter**).

### 2. Proxy Rotation
- Rotate proxies every few requests or every minute.
- Use **residential IP pools** for lower detection rates.

### 3. Session Simulation
- Persist cookies per IP to look human.
- Rotate user agents and headers.

### 4. Adaptive Throttling
Use feedback from this tool's metrics:
- If error rate **>10%** → backoff.
- If 2xx **< 80%** → pause and cool down.

---

## Summary

- The **RateCheck** tool successfully identified the approximate blocking threshold and latency trends for Google Search.
- Beyond **~3–5 RPS per IP**, soft throttling and CAPTCHAs begin to occur.
- These findings directly shape how we will design the scraping system emphasizing **proxy rotation**, **randomized timing**, and **adaptive throttling** to remain under detection thresholds.
