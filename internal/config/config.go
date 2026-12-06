package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type BackendConfig struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Weight int    `json:"weight"`
}

type HealthCheckConfig struct {
	IntervalSeconds int    `json:"interval_seconds"`
	TimeoutSeconds  int    `json:"timeout_seconds"`
	Path            string `json:"path"`
}

type Config struct {
	Port        int               `json:"port"`
	AdminPort   int               `json:"admin_port"`
	Algorithm   string            `json:"algorithm"`
	HealthCheck HealthCheckConfig `json:"health_check"`
	Backends    []BackendConfig   `json:"backends"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config

	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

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

	if err := c.HealthCheck.Validate(); err != nil {
		return err
	}

	return c.validateBackends()
}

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

func (c *Config) validateBackends() error {
	if len(c.Backends) == 0 {
		return fmt.Errorf("at least one backend is required")
	}

	names := make(map[string]bool)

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
