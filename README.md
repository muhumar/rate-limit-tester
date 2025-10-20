# RateCheck - Headless Simple Rate Limit Tester

A lightweight CLI tool to test rate-limiting behavior of web APIs (e.g., Google, REST APIs).

---

## Usage

```bash
go run ./cmd/ratecheck --target "https://www.google.com/search?q=golang" --max-rps 100 --duration 60s --ramp 10 --headless

```