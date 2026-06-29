package checker

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"api-health-checker/config"
)

// Result holds the outcome of a single health check against one API endpoint.
// It captures everything needed by the reporter to display results.
type Result struct {
	TargetName     string        // Human-readable name from config
	URL            string        // The URL that was tested
	Method         string        // HTTP method used (GET, POST, etc.)
	ExpectedStatus int           // The expected HTTP status code
	ActualStatus   int           // The actual HTTP status code received
	Latency        time.Duration // Time taken for the HTTP request
	Passed         bool          // Whether actual status matched expected
	Error          error         // Non-nil if a network/connection error occurred
}

// checkOne performs a single HTTP health check against the given target.
// It measures latency using time.Now() and time.Since(), compares the
// actual status code against the expected one, and returns a Result.
//
// Uses http.Client with a 10-second timeout and defer resp.Body.Close()
// for guaranteed resource cleanup.
func checkOne(target config.Target) Result {
	// Create HTTP client with timeout to prevent hanging on slow endpoints
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Build the HTTP request
	req, err := http.NewRequest(target.Method, target.URL, nil)
	if err != nil {
		return Result{
			TargetName:     target.Name,
			URL:            target.URL,
			Method:         target.Method,
			ExpectedStatus: target.ExpectedStatus,
			Passed:         false,
			Error:          fmt.Errorf("failed to create request: %w", err),
		}
	}

	// Set a User-Agent to avoid being blocked by some APIs
	req.Header.Set("User-Agent", "API-Health-Checker/1.0")

	// Measure latency: start timer, make request, stop timer
	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)

	// Handle network/connection errors
	if err != nil {
		return Result{
			TargetName:     target.Name,
			URL:            target.URL,
			Method:         target.Method,
			ExpectedStatus: target.ExpectedStatus,
			Latency:        latency,
			Passed:         false,
			Error:          fmt.Errorf("request failed: %w", err),
		}
	}
	defer resp.Body.Close() // Guaranteed cleanup of response body

	// Compare actual status code against expected
	passed := resp.StatusCode == target.ExpectedStatus

	return Result{
		TargetName:     target.Name,
		URL:            target.URL,
		Method:         target.Method,
		ExpectedStatus: target.ExpectedStatus,
		ActualStatus:   resp.StatusCode,
		Latency:        latency,
		Passed:         passed,
	}
}

// CheckAll is the concurrent execution engine. It launches one goroutine
// per target, collects results through a buffered channel, and returns
// all results once every goroutine has completed.
//
// Concurrency design:
//   - Buffered channel: make(chan Result, len(targets)) prevents goroutines
//     from blocking when writing results
//   - sync.WaitGroup: ensures main goroutine waits for all workers
//   - go func(t config.Target): parameter capture (not closure) prevents
//     the classic loop variable bug
//   - defer wg.Done(): guarantees counter decrement even on panic
func CheckAll(targets []config.Target) []Result {
	// Buffered channel — capacity = number of targets so goroutines
	// never block when sending results
	resultsChan := make(chan Result, len(targets))

	// WaitGroup tracks how many goroutines are still running
	var wg sync.WaitGroup

	// Launch one goroutine per target
	for _, target := range targets {
		wg.Add(1)
		// Parameter capture: 't' is a copy, not a reference to loop variable
		// This prevents the classic Go loop variable capture bug
		go func(t config.Target) {
			defer wg.Done() // Guaranteed decrement even if checkOne panics
			resultsChan <- checkOne(t)
		}(target)
	}

	// Close the channel once all goroutines complete
	// This runs in a separate goroutine so we don't block the collector
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	// Collect all results from the channel
	var results []Result
	for r := range resultsChan {
		results = append(results, r)
	}

	return results
}
