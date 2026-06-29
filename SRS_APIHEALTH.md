# 🔍 Automated API Health Checker & Tester

> A blazing-fast CLI tool written in **pure Go** — no external dependencies.  
> Tests dozens of API endpoints **concurrently** in seconds, not minutes.

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Standard Library Only](https://img.shields.io/badge/Dependencies-Zero%20(stdlib%20only)-brightgreen)](go.mod)

---

## 📋 Table of Contents

- [Demo Output](#-demo-output)
- [Features](#-features)
- [Project Structure](#-project-structure)
- [Quick Start](#-quick-start)
- [Configuration Format](#-configuration-format-targetsjson)
- [How It Works (Concurrency)](#-how-it-works-concurrency)
- [Go Concepts Demonstrated](#-go-concepts-demonstrated)
- [Roadmap](#-roadmap--post-mvp)

---

## 🎬 Demo Output

```
╔════════════════════════════════════════════╗
║      API Health Checker — Starting...      ║
║      Loaded 5 targets from: targets.json   ║
╚════════════════════════════════════════════╝

  ✅ PASS  [GET] JSONPlaceholder Posts
           Status: 200 | Latency: 142ms

  ✅ PASS  [GET] GitHub API Root
           Status: 200 | Latency: 287ms

  ✅ PASS  [GET] ReqRes Users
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

> **Note:** 5 endpoints with ~200ms avg latency = `~301ms` total (concurrent),  
> vs `~1,000ms` if done sequentially. That's the power of Goroutines. 🚀

---

## ✨ Features

### MVP (v1.0)
- ✅ **Concurrent HTTP Checking** — All endpoints tested simultaneously via Goroutines
- ✅ **JSON Config File** — Declarative target definition, no code changes needed
- ✅ **Status Code Validation** — Compare actual vs. expected HTTP status
- ✅ **Latency Measurement** — Response time per endpoint in milliseconds
- ✅ **Color-coded Output** — Green for PASS, Red for FAIL, instant readability
- ✅ **Summary Report** — Total endpoints, pass/fail counts, overall duration
- ✅ **Zero Dependencies** — 100% Go standard library (`net/http`, `encoding/json`, `sync`, `time`)
- ✅ **Error Handling** — Network errors, missing files, malformed JSON — all handled gracefully

### Post-MVP Roadmap
- 🔲 HTTP POST support with JSON body
- 🔲 Custom request headers (Authorization, etc.)
- 🔲 Retry logic with configurable attempts
- 🔲 Export report to JSON/HTML file
- 🔲 CLI flags (`-file`, `-timeout`, `-output`)
- 🔲 Unit tests with `net/http/httptest`

---

## 📁 Project Structure

```
api-health-checker/
├── main.go              # Entry point: CLI args, orchestration
├── targets.json         # Configuration file (your API targets)
├── go.mod               # Go module definition
│
├── config/
│   └── loader.go        # Target struct + LoadTargets() function
│
├── checker/
│   └── checker.go       # Result struct + CheckAll() concurrent engine
│
└── reporter/
    └── reporter.go      # PrintResult() + PrintSummary() with ANSI colors
```

---

## 🚀 Quick Start

### Prerequisites
- Go 1.21+ installed → verify with `go version`

### 1. Clone & Setup
```bash
git clone https://github.com/yourusername/api-health-checker.git
cd api-health-checker
```

### 2. Run Directly
```bash
go run main.go targets.json
```

### 3. Build Binary
```bash
# Build for current OS
go build -o api-health-checker main.go

# Run the binary
./api-health-checker targets.json          # Linux/macOS
.\api-health-checker.exe targets.json      # Windows
```

### 4. Cross-platform Build
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o api-health-checker.exe main.go

# Linux
GOOS=linux GOARCH=amd64 go build -o api-health-checker-linux main.go

# macOS
GOOS=darwin GOARCH=amd64 go build -o api-health-checker-mac main.go
```

---

## ⚙️ Configuration Format (`targets.json`)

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

| Field             | Type   | Required | Description                                      |
|-------------------|--------|----------|--------------------------------------------------|
| `name`            | string | ✅       | Human-readable label for this endpoint           |
| `url`             | string | ✅       | Full URL including `https://`                    |
| `method`          | string | ✅       | HTTP method (`GET` in v1.0)                      |
| `expected_status` | int    | ✅       | HTTP status code expected (e.g. `200`, `404`)    |

---

## ⚙️ How It Works (Concurrency)

The heart of this application is the concurrent execution engine in `checker/checker.go`:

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

**Key design decisions:**
- **Buffered channel** (`make(chan Result, len(targets))`) prevents goroutines from blocking when writing results
- **`sync.WaitGroup`** ensures the main goroutine waits for all workers before closing the channel
- **`go func(t config.Target)`** — parameter capture (not closure) prevents the classic loop variable bug
- **`defer wg.Done()`** guarantees the counter decrements even if the function panics

---

## 🎓 Go Concepts Demonstrated

This project is specifically designed to showcase these Go fundamentals:

| Concept | Where Used | Why It Matters |
|---|---|---|
| `Goroutines` | `checker.go` | Concurrent lightweight threads — core Go feature |
| `Buffered Channel` | `checker.go` | Non-blocking inter-goroutine communication |
| `sync.WaitGroup` | `checker.go` | Synchronization barrier for all workers |
| `Closure/Capture` | `checker.go` | Avoiding loop variable capture bug |
| `defer` | `loader.go`, `checker.go` | Guaranteed cleanup (file close, body close) |
| `Error Wrapping` | `loader.go` | `fmt.Errorf("%w")` for contextual errors |
| `Struct Tags` | `loader.go` | JSON field mapping declaratively |
| `http.Client` | `checker.go` | Reusable client with custom timeout |
| `os.Args` | `main.go` | CLI argument parsing |
| `ANSI Escape Codes` | `reporter.go` | Terminal colors without dependencies |

---

## 🗺️ Roadmap — Post-MVP

```
v1.0 (MVP) ──► v1.1 ──────────────► v1.2 ──────────────► v2.0
   │              │                     │                    │
   │         POST support          Export to JSON        YAML config
   │         Custom headers        Export to HTML        Unit Tests
   │         Timeout flags         CLI flags (-f/-t)     Retry logic
   │
   └── Current: basic GET, JSON config, concurrent, colored output
```

---

## 📄 License

MIT License — free to use, modify, and distribute.

---

> Built with ❤️ and pure Go standard library — no `go get` required.
