package main

import (
	"fmt"
	"os"
	"time"

	"api-health-checker/checker"
	"api-health-checker/config"
	"api-health-checker/reporter"
)

func main() {
	// ─── CLI Argument Parsing ───────────────────────────────────────────
	// Usage: go run main.go [targets.json]
	// Default config file is "targets.json" if no argument is provided.
	configFile := "targets.json"
	if len(os.Args) > 1 {
		configFile = os.Args[1]
	}

	// ─── Load Configuration ────────────────────────────────────────────
	// Parse the JSON config file into a slice of Target structs.
	// Exits gracefully with error message if file is missing or malformed.
	targets, err := config.LoadTargets(configFile)
	if err != nil {
		fmt.Printf("\n  ❌ Error: %s\n\n", err)
		os.Exit(1)
	}

	// ─── Display Header ────────────────────────────────────────────────
	// Show the startup banner with loaded target count.
	reporter.PrintHeader(configFile, len(targets))

	// ─── Execute Concurrent Health Checks ──────────────────────────────
	// All endpoints are tested simultaneously via goroutines.
	// The total duration measures wall-clock time (concurrent), which
	// should be significantly less than the sum of individual latencies.
	start := time.Now()
	results := checker.CheckAll(targets)
	totalDuration := time.Since(start)

	// ─── Display Individual Results ────────────────────────────────────
	// Print each endpoint's result with color-coded pass/fail status.
	for _, r := range results {
		reporter.PrintResult(r)
	}

	// ─── Display Summary ───────────────────────────────────────────────
	// Print the final summary with pass/fail counts and total duration.
	reporter.PrintSummary(results, totalDuration)

	// ─── Exit Code ─────────────────────────────────────────────────────
	// Exit with code 1 if any endpoint failed, for CI/CD integration.
	for _, r := range results {
		if !r.Passed {
			os.Exit(1)
		}
	}
}
