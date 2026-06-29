<div align="center">

# ⚡ API Health Checker

**A blazing-fast, concurrent API health monitoring tool built with pure Go.**

Test dozens of API endpoints simultaneously in seconds — zero external dependencies.

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-22c55e?style=for-the-badge)](LICENSE)
[![Dependencies](https://img.shields.io/badge/Dependencies-Zero-f59e0b?style=for-the-badge)](go.mod)
[![Platform](https://img.shields.io/badge/Platform-Win%20|%20Mac%20|%20Linux-8b5cf6?style=for-the-badge)](#-cross-platform-build)

<br/>

```
5 endpoints × ~200ms avg latency = ~300ms total (concurrent)
vs ~1,000ms sequential — that's the power of Goroutines 🚀
```

</div>

---

## 📸 Demo

```
╔════════════════════════════════════════════╗
║      API Health Checker — Starting...      ║
║      Loaded 5 targets from: targets.json   ║
╚════════════════════════════════════════════╝

  ✅ PASS  [GET] JSONPlaceholder Posts
           Status: 200 | Latency: 142ms

  ✅ PASS  [GET] GitHub API Root
           Status: 200 | Latency: 287ms

  ✅ PASS  [GET] HTTPBin GET
           Status: 200 | Latency: 198ms

  ✅ PASS  [GET] JSONPlaceholder Users
           Status: 200 | Latency: 155ms

  ❌ FAIL  [GET] Endpoint 404 Test
           Status: 404 (expected: 200) | Latency: 98ms

══════════════════ SUMMARY ══════════════════
  Total Endpoints : 5
  Passed          : 4  ✅
  Failed          : 1  ❌
  Total Duration  : 301ms (concurrent)
══════════════════════════════════════════════
```

---

## ✨ Features

<table>
<tr>
<td width="50%">

### 🚀 Performance
- **Concurrent execution** — all endpoints tested simultaneously via Goroutines
- **Buffered channels** — non-blocking inter-goroutine communication
- **Custom timeouts** — configurable per-request timeout (10s default)

</td>
<td width="50%">

### 🛡️ Reliability
- **Graceful error handling** — network errors, missing files, malformed JSON
- **Status validation** — compare actual vs expected HTTP status codes
- **Exit codes** — returns `1` on failure for CI/CD integration

</td>
</tr>
<tr>
<td width="50%">

### 📊 Reporting
- **Color-coded output** — green for PASS, red for FAIL
- **Latency tracking** — response time per endpoint in milliseconds
- **Summary report** — total, pass/fail counts, overall duration

</td>
<td width="50%">

### 📦 Zero Dependencies
- **100% Go standard library** — no `go get` required
- **Single binary** — compile once, run anywhere
- **Cross-platform** — Windows, macOS, Linux

</td>
</tr>
</table>

---

## 📁 Project Structure

```
api-health-checker/
│
├── main.go                 # Entry point — CLI args, orchestration
├── targets.json            # Configuration — your API targets
├── go.mod                  # Module definition (zero dependencies)
│
├── config/
│   └── loader.go           # Target struct + LoadTargets() parser
│
├── checker/
│   └── checker.go          # Result struct + CheckAll() concurrent engine
│
└── reporter/
    └── reporter.go         # PrintResult() + PrintSummary() with ANSI colors
```

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.21+** — verify with `go version`

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/api-health-checker.git
cd api-health-checker
```

### Usage

```bash
# Option 1: Run directly
go run main.go targets.json

# Option 2: Build and run
go build -o api-health-checker main.go
./api-health-checker targets.json          # Linux / macOS
.\api-health-checker.exe targets.json      # Windows

# Option 3: Use default config (targets.json)
go run main.go
```

### 🌍 Cross-Platform Build

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o api-health-checker.exe main.go

# Linux
GOOS=linux GOARCH=amd64 go build -o api-health-checker-linux main.go

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o api-health-checker-mac main.go

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o api-health-checker-mac-arm main.go
```

---

## ⚙️ Configuration

Create a `targets.json` file with your API endpoints:

```json
[
  {
    "name": "JSONPlaceholder Posts",
    "url": "https://jsonplaceholder.typicode.com/posts/1",
    "method": "GET",
    "expected_status": 200
  },
  {
    "name": "GitHub API Root",
    "url": "https://api.github.com",
    "method": "GET",
    "expected_status": 200
  },
  {
    "name": "Expected 404 Test",
    "url": "https://jsonplaceholder.typicode.com/nonexistent",
    "method": "GET",
    "expected_status": 404
  }
]
```

### Field Reference

| Field | Type | Required | Description |
|:------|:-----|:--------:|:------------|
| `name` | `string` | ✅ | Human-readable label for the endpoint |
| `url` | `string` | ✅ | Full URL including protocol (`https://`) |
| `method` | `string` | ✅ | HTTP method (`GET` for v1.0) |
| `expected_status` | `int` | ✅ | Expected HTTP status code (e.g., `200`, `404`) |

---

## ⚙️ How It Works

The concurrent execution engine is the heart of this tool:

```
                    ┌─────────────────────────────────────┐
                    │           CheckAll(targets)          │
                    └─────────────────┬───────────────────┘
                                      │
              ┌───────────────────────┼───────────────────────┐
              ▼                       ▼                       ▼
        [Goroutine 1]           [Goroutine 2]           [Goroutine N]
         checkOne(t1)            checkOne(t2)            checkOne(tN)
              │                       │                       │
              └───────────────────────┼───────────────────────┘
                                      │
                              [Buffered Channel]
                              results <- Result
                                      │
                               [WaitGroup.Wait()]
                                      │
                              close(results)
                                      │
                              []Result (collected)
```

### Key Design Decisions

| Decision | Rationale |
|:---------|:----------|
| **Buffered channel** | `make(chan Result, len(targets))` — prevents goroutines from blocking on write |
| **sync.WaitGroup** | Ensures main goroutine waits for all workers before closing channel |
| **Parameter capture** | `go func(t config.Target)` — prevents the classic loop variable bug |
| **defer wg.Done()** | Guarantees counter decrement even if the function panics |

---

## 🎓 Go Concepts Demonstrated

This project showcases essential Go fundamentals in a real-world context:

| Concept | Location | Purpose |
|:--------|:---------|:--------|
| Goroutines | `checker.go` | Concurrent lightweight threads |
| Buffered Channel | `checker.go` | Non-blocking inter-goroutine communication |
| sync.WaitGroup | `checker.go` | Synchronization barrier for workers |
| Closure / Capture | `checker.go` | Avoiding loop variable capture bug |
| defer | `loader.go` `checker.go` | Guaranteed cleanup (file, body close) |
| Error Wrapping | `loader.go` | `fmt.Errorf("%w")` for contextual errors |
| Struct Tags | `loader.go` | Declarative JSON field mapping |
| http.Client | `checker.go` | Reusable client with custom timeout |
| os.Args | `main.go` | CLI argument parsing |
| ANSI Escape Codes | `reporter.go` | Terminal colors without dependencies |

---

## 🗺️ Roadmap

```
v1.0 (Current)          v1.1                    v1.2                    v2.0
─────────────── ──► ─────────────── ──► ─────────────── ──► ───────────────
 ✅ GET requests      POST support         Export JSON          YAML config
 ✅ JSON config       Custom headers       Export HTML          Unit tests
 ✅ Concurrent        Timeout flags        CLI flags            Retry logic
 ✅ Color output      Auth tokens          Scheduling           Dashboard
```

<details>
<summary><strong>📋 Detailed Roadmap</strong></summary>

### v1.1 — Enhanced Requests
- [ ] HTTP POST/PUT/DELETE support with JSON body
- [ ] Custom request headers (Authorization, Content-Type)
- [ ] Configurable timeout per endpoint
- [ ] Bearer token / API key authentication

### v1.2 — Output & CLI
- [ ] Export results to JSON file
- [ ] Export results to HTML report
- [ ] CLI flags (`-file`, `-timeout`, `-output`, `-verbose`)
- [ ] Quiet mode for CI/CD pipelines

### v2.0 — Advanced
- [ ] YAML configuration support
- [ ] Retry logic with configurable attempts & backoff
- [ ] Scheduled monitoring (cron-style)
- [ ] Unit tests with `net/http/httptest`
- [ ] Response body validation (JSON path assertions)

</details>

---

## 🤝 Contributing

Contributions are welcome! Here's how to get started:

1. **Fork** this repository
2. **Create** a feature branch (`git checkout -b feature/amazing-feature`)
3. **Commit** your changes (`git commit -m 'Add amazing feature'`)
4. **Push** to the branch (`git push origin feature/amazing-feature`)
5. **Open** a Pull Request

---

## 📄 License

This project is licensed under the **MIT License** — see the [LICENSE](LICENSE) file for details.

---

<div align="center">

**Built with ❤️ and pure Go standard library — no `go get` required.**

<br/>

<sub>If you found this useful, consider giving it a ⭐</sub>

</div>
