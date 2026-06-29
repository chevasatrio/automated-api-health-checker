package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Target represents a single API endpoint to be health-checked.
// Fields are mapped from the JSON config file using struct tags.
type Target struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	Method         string `json:"method"`
	ExpectedStatus int    `json:"expected_status"`
}

// LoadTargets reads and parses the JSON configuration file containing
// API endpoint definitions. It returns a slice of Target structs.
//
// Error handling covers:
//   - File not found / permission errors
//   - Malformed JSON syntax
//   - Empty target list
//
// Uses defer for guaranteed file cleanup, and fmt.Errorf("%w") for
// error wrapping with context.
func LoadTargets(filename string) ([]Target, error) {
	// Open the JSON configuration file
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file '%s': %w", filename, err)
	}
	defer file.Close() // Guaranteed cleanup even if decode fails

	// Decode JSON into slice of Target structs
	var targets []Target
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&targets); err != nil {
		return nil, fmt.Errorf("failed to parse JSON in '%s': %w", filename, err)
	}

	// Validate that we have at least one target
	if len(targets) == 0 {
		return nil, fmt.Errorf("no targets found in '%s': file is empty or contains an empty array", filename)
	}

	// Validate each target has required fields
	for i, t := range targets {
		if t.Name == "" {
			return nil, fmt.Errorf("target #%d in '%s': missing required field 'name'", i+1, filename)
		}
		if t.URL == "" {
			return nil, fmt.Errorf("target '%s' in '%s': missing required field 'url'", t.Name, filename)
		}
		if t.Method == "" {
			return nil, fmt.Errorf("target '%s' in '%s': missing required field 'method'", t.Name, filename)
		}
		if t.ExpectedStatus == 0 {
			return nil, fmt.Errorf("target '%s' in '%s': missing required field 'expected_status'", t.Name, filename)
		}
	}

	return targets, nil
}
