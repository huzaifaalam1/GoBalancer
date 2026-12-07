/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/config/config_test.go
 *
 * Description: Tests config behavior using Go testing fixtures and assertions.
 * Operational requirements: Go 1.27.4; run go test from the repository root. Tests create their own fixtures.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

/*
 * validConfig: Construct a valid configuration fixture.
 * Preconditions: None.
 * Postconditions: Returns configuration for validation tests.
 * Parameters: None.
 * Returns: Valid Config value.
 */
func validConfig() Config {
	return Config{
		Port:      8080,
		AdminPort: 9090,
		Algorithm: "round-robin",
		HealthCheck: HealthCheckConfig{
			IntervalSeconds: 3,
			TimeoutSeconds:  1,
			Path:            "/health",
		},
		Backends: []BackendConfig{
			{
				Name:   "backend-1",
				URL:    "http://localhost:8081",
				Weight: 4,
			},
		},
	}
}

/*
 * TestValidateConfig: Verify a valid configuration passes validation.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestValidateConfig(t *testing.T) {
	// cfg: configuration values.
	cfg := validConfig()

	// err: error returned by the operation.
	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

/*
 * TestInvalidConfig: Verify individual invalid configuration mutations are rejected.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestInvalidConfig(t *testing.T) {
	// tests: table of test inputs and expectations.
	tests := []struct {
		name   string
		modify func(*Config)
	}{
		{
			name: "invalid balancer port",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Port = 0
			},
		},
		{
			name: "invalid admin port",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.AdminPort = 70000
			},
		},
		{
			name: "duplicate ports",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.AdminPort = c.Port
			},
		},
		{
			name: "unsupported algorithm",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Algorithm = "random"
			},
		},
		{
			name: "no backends",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Backends = nil
			},
		},
		{
			name: "invalid backend weight",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Backends[0].Weight = 0
			},
		},
		{
			name: "duplicate backend name",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Backends = append(c.Backends, c.Backends[0])
			},
		},
		{
			name: "empty backend name",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Backends[0].Name = ""
			},
		},
		{
			name: "empty backend URL",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.Backends[0].URL = ""
			},
		},
		{
			name: "invalid health check interval",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.HealthCheck.IntervalSeconds = 0
			},
		},
		{
			name: "invalid health check timeout",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.HealthCheck.TimeoutSeconds = 0
			},
		},
		{
			name: "timeout exceeds interval",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.HealthCheck.TimeoutSeconds = 10
			},
		},
		{
			name: "invalid health check path",
			/*
			 * Test mutation callback: introduce the invalid condition identified by the enclosing test case.
			 * Preconditions: Enclosing operation has initialized the captured state.
			 * Postconditions: Fixture has the selected invalid setting.
			 * Parameters: c (IN/OUT) - configuration fixture to mutate.
			 * Returns: None.
			 */
			modify: func(c *Config) {
				c.HealthCheck.Path = "health"
			},
		},
	}

	// tt: current table-driven test case.
	for _, tt := range tests {
		/*
		 * Subtest callback: execute the assertions for the selected test case.
		 * Preconditions: Enclosing operation has initialized the captured state.
		 * Postconditions: Reports any failed expectations.
		 * Parameters: t (IN/OUT) - subtest handle for assertions and cleanup.
		 * Returns: None.
		 */
		t.Run(tt.name, func(t *testing.T) {
			// cfg: configuration values.
			cfg := validConfig()
			tt.modify(&cfg)

			// err: error returned by the operation.
			if err := cfg.Validate(); err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

/*
 * TestLoadConfig: Verify valid JSON loaded from a temporary file produces expected configuration.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLoadConfig(t *testing.T) {
	// cfg: configuration values.
	cfg := validConfig()

	// data: file or payload bytes; err: error returned by the operation.
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// path: configuration or request path.
	path := filepath.Join(t.TempDir(), "config.json")

	// err: error returned by the operation.
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

	// loaded: configuration read from disk; err: error returned by the operation.
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Port != cfg.Port {
		t.Errorf("expected port %d, got %d", cfg.Port, loaded.Port)
	}

	if loaded.Algorithm != cfg.Algorithm {
		t.Errorf("unexpected algorithm: %s", loaded.Algorithm)
	}

	if len(loaded.Backends) != len(cfg.Backends) {
		t.Error("unexpected number of backends")
	}
}

/*
 * TestLoadConfigMissingFile: Verify a missing file yields a load error.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLoadConfigMissingFile(t *testing.T) {
	// path: configuration or request path.
	path := filepath.Join(t.TempDir(), "missing.json")

	// err: error returned by the operation.
	if _, err := LoadConfig(path); err == nil {
		t.Error("expected file not found error")
	}
}

/*
 * TestLoadConfigInvalidJSON: Verify malformed JSON yields a load error.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLoadConfigInvalidJSON(t *testing.T) {
	// path: configuration or request path.
	path := filepath.Join(t.TempDir(), "config.json")

	// err: error returned by the operation.
	if err := os.WriteFile(path, []byte("{invalid}"), 0600); err != nil {
		t.Fatal(err)
	}

	// err: error returned by the operation.
	if _, err := LoadConfig(path); err == nil {
		t.Error("expected JSON parsing error")
	}
}

/*
 * TestLoadConfigInvalidValues: Verify invalid decoded settings yield a validation error.
 * Preconditions: Go test supplies a valid test handle.
 * Postconditions: Reports assertion failures through the test handle; registered cleanup runs.
 * Parameters:
 *     t (IN/OUT) - test handle for assertions and cleanup.
 * Returns: None.
 */
func TestLoadConfigInvalidValues(t *testing.T) {
	// path: configuration or request path.
	path := filepath.Join(t.TempDir(), "config.json")

	// err: error returned by the operation.
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}

	// err: error returned by the operation.
	if _, err := LoadConfig(path); err == nil {
		t.Error("expected configuration validation error")
	}
}
