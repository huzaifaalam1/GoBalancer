package config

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
