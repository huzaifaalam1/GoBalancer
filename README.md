# GoBalancer

A concurrent Layer 7 HTTP load balancer written in Go for the CSC 372 Programming Languages final project.

## Planned Features

- HTTP reverse proxy
- Round-robin routing
- Weighted round-robin routing
- Least-connections routing
- Concurrent backend health checks
- Automatic failover and recovery
- Thread-safe backend management
- JSON configuration
- Real-time monitoring dashboard

## Requirements

- Go 1.22 or newer
- Git
- Docker (optional)

## Project Structure

| Directory | Purpose |
|---|---|
| `cmd/balancer/` | Load balancer entry point |
| `cmd/backend/` | Backend server simulator |
| `internal/backend/` | Shared backend model and pool |
| `internal/balancer/` | Reverse proxy and routing algorithms |
| `internal/config/` | Configuration management |
| `internal/health/` | Concurrent health checking |
| `internal/metrics/` | Monitoring API |
| `web/` | Monitoring dashboard |
| `tests/` | Integration tests |

## Developer 1 — Core Load Balancer

- HTTP reverse proxy
- Round robin
- Weighted round robin
- Least connections
- Configuration loading and validation
- Backend initialization
- Proxy error handling
- Routing algorithm tests
- Main application integration

Branch: `feature/core`

## Developer 2 — Reliability and Monitoring

- Configurable backend HTTP server
- Concurrent periodic health checks
- Automatic failure detection and recovery
- JSON metrics endpoint
- HTML/CSS/JavaScript monitoring dashboard
- Health checker and integration tests
- Docker Compose (optional)

Branch: `feature/monitoring`

## Shared Backend Pool

The shared backend pool is implemented in `internal/backend/pool.go`.

| Method | Purpose |
|---|---|
| `NewPool()` | Initialize the backend pool |
| `Backends()` | Retrieve configured backends |
| `SetHealth()` | Update backend availability |
| `Snapshot()` | Retrieve backend statistics |
| `Acquire()` | Select and reserve a healthy backend |
| `Release()` | Release an active request |

Health status updates should use `SetHealth()` to synchronize with routing decisions. Backend metadata remains fixed after initialization.

## Backend API

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/` | Return backend identity |
| GET | `/health` | Return HTTP 200 when healthy |
| GET | `/work?delay=2000` | Simulate processing delay in milliseconds |
| POST | `/echo` | Return the submitted request body |

## Port Assignments

| Port | Service |
|---|---|
| 8080 | Load balancer |
| 8081 | Backend 1 |
| 8082 | Backend 2 |
| 8083 | Backend 3 |
| 9090 | Monitoring dashboard |

## Monitoring Requirements

The health checker should perform an initial health check followed by periodic concurrent checks. The interval, timeout, and endpoint are defined in `config.json`.

The metrics endpoint will be available at `GET /admin/stats` on port 9090. The dashboard should retrieve statistics from this endpoint every second.

The monitoring components should use the shared backend pool rather than maintain duplicate backend state.

## Development Commands

```bash
go fmt ./...
go mod tidy
go build ./...
go vet ./...
go test -race ./...
```

## Collaboration

Developers should work on their respective feature branches. Changes to shared interfaces must be communicated before implementation.

## Current Status

The initial project structure, shared backend model, backend pool, configuration structs, and component interfaces have been established. Individual features are under development.