/*
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif
 * Course: CSC 372 - Comparative Programming Languages
 * Assignment: Final Project - GoBalancer
 * Institution: University of Arizona
 * Instructor: Prof. Lester I. McCann
 * Graduate TA: Muhammad Bilal
 * Undergraduate TAs: Hansen Pranata, Claire Srodawa
 * Due date: December 7, 2026
 * File: internal/config/config.go
 *
 * Description: Loads JSON configuration and validates ports, algorithms, health settings and backend definitions.
 * Operational requirements: Go 1.27.4; run from the repository root. Runtime settings are in config.json.
 * Known limitations: No additional file-specific defect identified in the baseline; see README for project limitations.
 */

package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

/*
 * BackendConfig: Represents JSON settings for an individual backend.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: config. Dependencies (file): encoding/json, fmt, os, strings.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: none.
 */
type BackendConfig struct {
	Name   string `json:"name"`   // backend identifier.
	URL    string `json:"url"`    // backend destination URL.
	Weight int    `json:"weight"` // relative routing weight.
}

/*
 * HealthCheckConfig: Represents interval, timeout and endpoint settings for health probes.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: config. Dependencies (file): encoding/json, fmt, os, strings.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: Validate.
 */
type HealthCheckConfig struct {
	IntervalSeconds int    `json:"interval_seconds"` // time between health checks in seconds.
	TimeoutSeconds  int    `json:"timeout_seconds"`  // health request timeout in seconds.
	Path            string `json:"path"`             // health endpoint path.
}

/*
 * Config: Holds validated runtime ports, algorithm, health settings and backend entries.
 * Authors: Syed Muhammad Huzaifa Alam, Safwan Asif.
 * Package: config. Dependencies (file): encoding/json, fmt, os, strings.
 * Inheritance: None (Go uses interfaces and composition).
 * Fields: documented at declarations below.
 * Constructor: None; initialized by literal or containing code.
 * Methods: Validate, validateBackends.
 */
type Config struct {
	Port        int               `json:"port"`         // TCP listening port.
	AdminPort   int               `json:"admin_port"`   // administrative TCP port.
	Algorithm   string            `json:"algorithm"`    // configured routing algorithm.
	HealthCheck HealthCheckConfig `json:"health_check"` // health monitoring settings.
	Backends    []BackendConfig   `json:"backends"`     // per-backend entries or statistics.
}

/*
 * LoadConfig: Read, decode and validate JSON configuration from disk.
 * Preconditions: Path names a configuration file.
 * Postconditions: Returns validated configuration or an error.
 * Parameters:
 *     path (IN) - file path or HTTP request path.
 * Returns: Validated configuration pointer and nil, or nil and a read, decode or validation error.
 */
func LoadConfig(path string) (*Config, error) {
	// data: file or payload bytes; err: error returned by the operation.
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	// cfg: configuration values.
	var cfg Config

	// err: error returned by the operation.
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// err: error returned by the operation.
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

/*
 * Validate: Check the receiver configuration against supported constraints.
 * Preconditions: Receiver contains configuration values.
 * Postconditions: Configuration is unchanged; invalid values produce an error.
 * Parameters:
 *     c (IN) - receiver providing method state.
 * Returns: Nil for valid configuration; otherwise a descriptive validation error.
 */
func (c *Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid balancer port: %d", c.Port)
	}

	if c.AdminPort < 1 || c.AdminPort > 65535 {
		return fmt.Errorf("invalid admin port: %d", c.AdminPort)
	}

	if c.Port == c.AdminPort {
		return fmt.Errorf("balancer and admin ports must differ")
	}

	switch c.Algorithm {
	case "round-robin", "weighted-round-robin", "least-connections":
	default:
		return fmt.Errorf("unsupported algorithm: %s", c.Algorithm)
	}

	// err: error returned by the operation.
	if err := c.HealthCheck.Validate(); err != nil {
		return err
	}

	return c.validateBackends()
}

/*
 * Validate: Check the receiver configuration against supported constraints.
 * Preconditions: Receiver contains configuration values.
 * Postconditions: Configuration is unchanged; invalid values produce an error.
 * Parameters:
 *     h (IN) - receiver providing method state.
 * Returns: Nil for valid configuration; otherwise a descriptive validation error.
 */
func (h HealthCheckConfig) Validate() error {
	if h.IntervalSeconds <= 0 {
		return fmt.Errorf("health check interval must be positive")
	}

	if h.TimeoutSeconds <= 0 {
		return fmt.Errorf("health check timeout must be positive")
	}

	if h.TimeoutSeconds > h.IntervalSeconds {
		return fmt.Errorf("health check timeout cannot exceed interval")
	}

	if !strings.HasPrefix(h.Path, "/") {
		return fmt.Errorf("health check path must start with /")
	}

	return nil
}

/*
 * validateBackends: Validate nonempty backend list, unique names, URLs and positive weights.
 * Preconditions: Configuration receiver is initialized.
 * Postconditions: Returns an error for the first invalid condition or nil.
 * Parameters:
 *     c (IN) - receiver providing method state.
 * Returns: Nil for valid entries; otherwise a descriptive validation error.
 */
func (c *Config) validateBackends() error {
	if len(c.Backends) == 0 {
		return fmt.Errorf("at least one backend is required")
	}

	// names: set of previously encountered backend names.
	names := make(map[string]bool)

	// b: backend under consideration.
	for _, b := range c.Backends {
		if strings.TrimSpace(b.Name) == "" {
			return fmt.Errorf("backend name cannot be empty")
		}

		if names[b.Name] {
			return fmt.Errorf("duplicate backend name: %s", b.Name)
		}

		names[b.Name] = true

		if strings.TrimSpace(b.URL) == "" {
			return fmt.Errorf("backend %s has an empty URL", b.Name)
		}

		if b.Weight <= 0 {
			return fmt.Errorf("backend %s must have a positive weight", b.Name)
		}
	}

	return nil
}
