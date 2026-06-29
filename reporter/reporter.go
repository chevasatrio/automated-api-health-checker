package reporter

import (
	"fmt"
	"time"

	"api-health-checker/checker"
)

// ANSI escape codes for terminal color output.
// These work on most modern terminals (Linux, macOS, Windows Terminal, VS Code).
// No external dependencies needed — just raw escape sequences.
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
)

// PrintHeader displays the startup banner with the loaded config info.
// Uses Unicode box-drawing characters for a polished CLI appearance.
func PrintHeader(filename string, targetCount int) {
	fmt.Println()
	fmt.Printf("%s%s╔════════════════════════════════════════════╗%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s║      API Health Checker — Starting...      ║%s\n", colorBold, colorCyan, colorReset)
	fmt.Printf("%s%s║      Loaded %d targets from: %-14s ║%s\n", colorBold, colorCyan, targetCount, filename, colorReset)
	fmt.Printf("%s%s╚════════════════════════════════════════════╝%s\n", colorBold, colorCyan, colorReset)
	fmt.Println()
}

// PrintResult displays the outcome of a single endpoint health check.
// Color-coded: green ✅ for PASS, red ❌ for FAIL.
// Shows method, endpoint name, status code, and latency.
func PrintResult(r checker.Result) {
	if r.Error != nil {
		// Network error — no status code available
		fmt.Printf("  %s❌ FAIL%s  [%s] %s\n", colorRed, colorReset, r.Method, r.TargetName)
		fmt.Printf("           %sError: %s%s\n", colorRed, r.Error.Error(), colorReset)
		fmt.Println()
		return
	}

	if r.Passed {
		// Status code matched expected — PASS
		fmt.Printf("  %s✅ PASS%s  [%s] %s\n", colorGreen, colorReset, r.Method, r.TargetName)
		fmt.Printf("           Status: %s%d%s | Latency: %s%dms%s\n",
			colorGreen, r.ActualStatus, colorReset,
			colorDim, r.Latency.Milliseconds(), colorReset)
	} else {
		// Status code mismatch — FAIL
		fmt.Printf("  %s❌ FAIL%s  [%s] %s\n", colorRed, colorReset, r.Method, r.TargetName)
		fmt.Printf("           Status: %s%d%s (expected: %d) | Latency: %s%dms%s\n",
			colorRed, r.ActualStatus, colorReset,
			r.ExpectedStatus,
			colorDim, r.Latency.Milliseconds(), colorReset)
	}
	fmt.Println()
}

// PrintSummary displays the final summary report after all checks complete.
// Shows total endpoints, pass/fail counts, and total concurrent duration.
func PrintSummary(results []checker.Result, totalDuration time.Duration) {
	// Count passed and failed
	passed := 0
	failed := 0
	for _, r := range results {
		if r.Passed {
			passed++
		} else {
			failed++
		}
	}

	total := len(results)

	// Print summary box
	fmt.Printf("%s══════════════════ SUMMARY ══════════════════%s\n", colorBold, colorReset)
	fmt.Printf("  Total Endpoints : %s%d%s\n", colorBold, total, colorReset)
	fmt.Printf("  Passed          : %s%d  ✅%s\n", colorGreen, passed, colorReset)
	fmt.Printf("  Failed          : %s%d  ❌%s\n", colorRed, failed, colorReset)
	fmt.Printf("  Total Duration  : %s%dms%s (concurrent)\n", colorYellow, totalDuration.Milliseconds(), colorReset)
	fmt.Printf("%s══════════════════════════════════════════════%s\n", colorBold, colorReset)
	fmt.Println()
}
