package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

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

func TestValidateConfig(t *testing.T) {
	cfg := validConfig()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestInvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Config)
	}{
		{
			name: "invalid balancer port",
			modify: func(c *Config) {
				c.Port = 0
			},
		},
		{
			name: "invalid admin port",
			modify: func(c *Config) {
				c.AdminPort = 70000
			},
		},
		{
			name: "duplicate ports",
			modify: func(c *Config) {
				c.AdminPort = c.Port
			},
		},
		{
			name: "unsupported algorithm",
			modify: func(c *Config) {
				c.Algorithm = "random"
			},
		},
		{
			name: "no backends",
			modify: func(c *Config) {
				c.Backends = nil
			},
		},
		{
			name: "invalid backend weight",
			modify: func(c *Config) {
				c.Backends[0].Weight = 0
			},
		},
		{
			name: "duplicate backend name",
			modify: func(c *Config) {
				c.Backends = append(c.Backends, c.Backends[0])
			},
		},
		{
			name: "empty backend name",
			modify: func(c *Config) {
				c.Backends[0].Name = ""
			},
		},
		{
			name: "empty backend URL",
			modify: func(c *Config) {
				c.Backends[0].URL = ""
			},
		},
		{
			name: "invalid health check interval",
			modify: func(c *Config) {
				c.HealthCheck.IntervalSeconds = 0
			},
		},
		{
			name: "invalid health check timeout",
			modify: func(c *Config) {
				c.HealthCheck.TimeoutSeconds = 0
			},
		},
		{
			name: "timeout exceeds interval",
			modify: func(c *Config) {
				c.HealthCheck.TimeoutSeconds = 10
			},
		},
		{
			name: "invalid health check path",
			modify: func(c *Config) {
				c.HealthCheck.Path = "health"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.modify(&cfg)

			if err := cfg.Validate(); err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	cfg := validConfig()

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "config.json")

	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}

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

func TestLoadConfigMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	if _, err := LoadConfig(path); err == nil {
		t.Error("expected file not found error")
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := os.WriteFile(path, []byte("{invalid}"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadConfig(path); err == nil {
		t.Error("expected JSON parsing error")
	}
}

func TestLoadConfigInvalidValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")

	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadConfig(path); err == nil {
		t.Error("expected configuration validation error")
	}
}
