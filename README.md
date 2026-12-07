# GoBalancer

- **Authors:** Syed Muhammad Huzaifa Alam and Safwan Asif
- **Course:** CSC 372 — Comparative Programming Languages
- **Instructor:** Prof. Lester I. McCann
- **Graduate TA:** Muhammad Bilal
- **Undergraduate TAs:** Hansen Pranata, Claire Srodawa
- **Due Date:** December 7, 2026

A concurrent Layer 7 HTTP load balancer written in Go, featuring configurable
routing strategies, automatic backend health monitoring, failure recovery,
and a real-time monitoring dashboard.

Developed as the CSC 372 Programming Languages final project at the
University of Arizona.

## Project Highlights

| Metric | Result |
|---|---:|
| Load balancing algorithms | 3 |
| Peak measured throughput | 16,872.63 requests/sec |
| Total benchmark requests | 114,000 |
| Reported benchmark failures | 0 |
| Combined internal statement coverage | 94.8% |
| Maximum tested concurrency | 200 |
| Detected data races during testing | 0 |

## Features

- Layer 7 HTTP reverse proxy
- Round Robin load balancing
- Smooth Weighted Round Robin load balancing
- Least Connections load balancing with rotating tie-breaking
- Thread-safe backend pool management
- Concurrent periodic backend health checks
- Automatic backend failure detection and recovery
- Configurable connection pooling and transport timeouts
- Graceful handling of unavailable backends
- JSON-based configuration and validation
- Real-time monitoring dashboard
- Per-backend and aggregate request statistics
- Configurable backend server simulator
- Coordinated graceful shutdown
- Unit, concurrency, and automated integration tests
- Reproducible performance benchmarks

## Architecture

GoBalancer acts as an intermediary between incoming HTTP clients and a pool
of backend servers. Incoming requests are routed to healthy backends using
the configured load balancing strategy.

The routing engine, health checker, and metrics collector share a single
thread-safe backend pool, ensuring that routing decisions and monitoring
statistics reflect the same backend state.

```mermaid
flowchart TD
    Client[HTTP Clients] --> LB["GoBalancer :8080"]
    LB --> Strategy[Routing Strategy]
    Strategy --> Pool[Thread-Safe Backend Pool]

    Pool --> B1["Backend 1 :8081"]
    Pool --> B2["Backend 2 :8082"]
    Pool --> B3["Backend 3 :8083"]

    Health[Concurrent Health Checker] -.-> B1
    Health -.-> B2
    Health -.-> B3
    Health --> Pool

    Pool --> Metrics[Metrics Collector]
    Metrics --> Admin["Admin Server :9090"]
    Admin --> Dashboard[Monitoring Dashboard]
```

## Load Balancing Algorithms

### Round Robin

Distributes incoming requests sequentially across available healthy
backends.

For three healthy backends, the routing sequence is:

```
Backend 1 → Backend 2 → Backend 3 → Backend 1 → ...
```

This strategy is suitable for environments where backend servers have
similar processing capabilities.

### Smooth Weighted Round Robin

Distributes requests proportionally according to configurable backend
weights while maintaining a smooth routing sequence.

The default backend weights are 4:2:1.

| Backend | Weight | Expected Traffic Share |
|---|---:|---:|
| Backend 1 | 4 | 57.14% |
| Backend 2 | 2 | 28.57% |
| Backend 3 | 1 | 14.29% |

An example routing sequence is:

```
Backend 1 → Backend 2 → Backend 1 → Backend 3
→ Backend 1 → Backend 2 → Backend 1
```

When a backend becomes unhealthy, traffic is redistributed among the
remaining healthy backends according to their weights.

### Least Connections

Routes incoming requests to the healthy backend with the fewest active
requests.

For example:

| Backend | Active Requests |
|---|---:|
| Backend 1 | 5 |
| Backend 2 | 2 |
| Backend 3 | 4 |

The next request is routed to Backend 2.

Rotating tie-breaking prevents the algorithm from repeatedly selecting
the same backend when multiple servers have equal active request counts.

This strategy is particularly useful when request processing durations
vary or backend workloads are uneven.

## Why Go?

Go was selected because its concurrency model and standard networking
library are well suited to developing network infrastructure.

| Go Feature | Application in GoBalancer |
|---|---|
| Goroutines | Concurrent HTTP servers, request processing, and health checks |
| Channels | Server error communication and shutdown coordination |
| Mutexes | Synchronization of backend selection and health updates |
| Atomic operations | Thread-safe request counters and backend health state |
| Interfaces | Interchangeable load balancing strategies |
| Context | Request cancellation, health check cancellation, and graceful shutdown |
| WaitGroups | Synchronization of concurrent backend health checks |
| Structs | Backend models, configuration, and monitoring statistics |
| JSON struct tags | Configuration parsing and metrics serialization |
| `defer` | Resource cleanup and request counter management |
| `net/http` | HTTP servers, clients, and request handling |
| `net/http/httputil` | Reverse proxy implementation |
| `net/http/httptest` | Automated HTTP integration testing |
| Race detector | Detection of concurrent memory access issues |

The application uses Go's standard library without requiring external
Go packages.

## Requirements

- Go toolchain compatible with the version specified in `go.mod`
- Git
- ApacheBench (optional, for performance benchmarking)
- Python 3 (optional, for mixed-workload benchmarking)
- A modern web browser for the monitoring dashboard

Development and benchmarking were performed using Go 1.27.4 on macOS
ARM64.

## Getting Started

### 1. Clone the Repository

```bash
git clone git@github.com:huzaifaalam1/GoBalancer.git
cd GoBalancer
```

### 2. Build the Application

```bash
go mod tidy
go build ./...
```

### 3. Start the Backend Servers

Open three separate terminal windows or tabs from the project root.

**Backend 1:**

```bash
go run ./cmd/backend -port 8081 -name backend-1
```

**Backend 2:**

```bash
go run ./cmd/backend -port 8082 -name backend-2
```

**Backend 3:**

```bash
go run ./cmd/backend -port 8083 -name backend-3
```

### 4. Start GoBalancer

In a separate terminal, run:

```bash
go run ./cmd/balancer
```

GoBalancer performs initial health checks before making backend servers
eligible for incoming traffic.

### 5. Send Requests

```bash
curl http://127.0.0.1:8080/
```

Example response:

```json
{
  "server": "backend-1",
  "port": 8081,
  "message": "Request processed successfully",
  "processing_time_ms": 0
}
```

Send multiple requests to observe the configured routing strategy:

```bash
for i in {1..9}; do
    curl -s http://127.0.0.1:8080/
done
```

### 6. Open the Monitoring Dashboard

Navigate to:

```
http://127.0.0.1:9090
```

The monitoring dashboard is served directly by GoBalancer. No
additional frontend development server or package installation is
required.

## Configuration

GoBalancer uses `config.json` for server configuration, routing strategy,
health check settings, and backend definitions.

```json
{
  "port": 8080,
  "admin_port": 9090,
  "algorithm": "round-robin",
  "health_check": {
    "interval_seconds": 3,
    "timeout_seconds": 1,
    "path": "/health"
  },
  "backends": [
    {
      "name": "backend-1",
      "url": "http://localhost:8081",
      "weight": 4
    },
    {
      "name": "backend-2",
      "url": "http://localhost:8082",
      "weight": 2
    },
    {
      "name": "backend-3",
      "url": "http://localhost:8083",
      "weight": 1
    }
  ]
}
```

### Supported Routing Strategies

| Configuration Value | Strategy |
|---|---|
| `round-robin` | Round Robin |
| `weighted-round-robin` | Smooth Weighted Round Robin |
| `least-connections` | Least Connections |

Restart GoBalancer after modifying the configuration.

A custom configuration file can also be supplied:

```bash
go run ./cmd/balancer -config custom-config.json
```

### Configuration Validation

The configuration loader validates:

- Valid load balancer and administrative ports
- Distinct load balancer and administrative ports
- Supported routing strategies
- Positive health check intervals and timeouts
- Valid health check paths
- At least one configured backend
- Unique backend names
- Non-empty backend URLs
- Positive backend weights

Backend URL validity is additionally checked during backend initialization.

## Port Assignments

| Port | Service |
|---|---|
| 8080 | Load balancer |
| 8081 | Backend 1 |
| 8082 | Backend 2 |
| 8083 | Backend 3 |
| 9090 | Monitoring dashboard and metrics API |

The administrative server binds to the loopback interface to prevent
direct external access to the unauthenticated monitoring endpoints.

## Backend API

The backend simulator provides endpoints for testing request forwarding,
health monitoring, and varying request workloads.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/` | Returns backend identity and response information |
| GET | `/health` | Reports backend availability |
| GET | `/work?delay=2000` | Simulates a processing delay in milliseconds |
| POST | `/echo` | Returns the submitted request body |

### Simulated Workload

```bash
curl "http://127.0.0.1:8080/work?delay=2000"
```

### Request Body Forwarding

```bash
curl -X POST http://127.0.0.1:8080/echo \
    -H "Content-Type: application/json" \
    -d '{"message":"Hello from GoBalancer"}'
```

## Health Checking and Fault Tolerance

GoBalancer performs concurrent health checks against all configured
backend servers.

By default:

- Health checks run every 3 seconds.
- Each health check has a 1-second timeout.
- A successful HTTP 200 response indicates backend availability.
- Connection failures, unsuccessful HTTP status codes, and detected
  response timeouts mark backends unhealthy.

```mermaid
flowchart TD
    A[Perform Health Check] --> B{Successful Response?}
    B -->|Yes| C[Mark Backend Healthy]
    B -->|No| D[Mark Backend Unhealthy]
    C --> E[Eligible for Routing]
    D --> F[Excluded from Routing]
    E --> G[Wait for Next Check]
    F --> G
    G --> A
```

Unhealthy backends are automatically removed from routing consideration.
When a backend becomes available again, it automatically rejoins the
routing pool without requiring a load balancer restart.

If all backends become unavailable, GoBalancer returns:

```
HTTP 503 Service Unavailable
No healthy backends available
```

Proxy connection failures and upstream timeouts are handled separately
through the reverse proxy error handler.

Because health checks are periodic, a request may encounter a proxy
error during the interval between a backend failure and its detection.

## Monitoring Dashboard

The monitoring dashboard provides real-time visibility into the state
of the load balancing system.

Features include:

- Current routing algorithm
- Application uptime
- Healthy and unhealthy backend counts
- Total assigned requests
- Active requests
- Proxy failures
- Individual backend statistics
- Traffic distribution charts
- Request history
- Backend health transition events
- Connection status monitoring
- Automatic metrics refresh

### Metrics API

The dashboard retrieves statistics from:

```
GET http://127.0.0.1:9090/admin/stats
```

The API exposes aggregate and per-backend statistics using JSON.

```bash
curl -s http://127.0.0.1:9090/admin/stats | python3 -m json.tool
```

Example response fields:

| Field | Description |
|---|---|
| `algorithm` | Current routing strategy |
| `uptime_seconds` | Application uptime |
| `total_backends` | Number of configured backends |
| `healthy_backends` | Number of healthy backends |
| `unhealthy_backends` | Number of unhealthy backends |
| `total_requests` | Requests assigned to backends |
| `active_requests` | Requests currently being processed |
| `failed_requests` | Recorded proxy failures |
| `timestamp` | Metrics collection timestamp |
| `backends` | Individual backend statistics |

Requests rejected before backend assignment, such as requests received
when every backend is unhealthy, are not included in the per-backend
request counters.

Metrics are maintained in memory and reset when GoBalancer restarts.

## Shared Backend Pool

The shared backend pool is implemented in `internal/backend/pool.go`.

| Method | Purpose |
|---|---|
| `NewPool()` | Initialize the backend pool |
| `Backends()` | Retrieve configured backends |
| `SetHealth()` | Safely update backend availability |
| `Snapshot()` | Retrieve backend statistics |
| `Acquire()` | Select and reserve a healthy backend |
| `Release()` | Decrement the active request counter |

Backend acquisition and health updates are synchronized using a mutex.
Request counters and health state use atomic operations.

The shared pool allows routing, health checking, and monitoring to
operate concurrently without maintaining duplicate backend state.

## Graceful Shutdown

GoBalancer handles interrupt and termination signals.

During shutdown, the application:

1. Cancels the background health checker.
2. Stops accepting new connections on both HTTP servers.
3. Allows active requests to complete.
4. Enforces a 15-second graceful shutdown timeout.
5. Force-closes servers if graceful shutdown fails.
6. Waits for the health checker to terminate.
7. Aggregates and reports shutdown errors.

Both the load balancer and administrative HTTP server are shut down
concurrently.

Press `Ctrl + C` in the GoBalancer terminal to initiate shutdown.

## Project Structure

```text
GoBalancer/
├── benchmarks/
│   ├── mixed_workload.py
│   └── results/
├── cmd/
│   ├── backend/
│   │   └── main.go
│   └── balancer/
│       └── main.go
├── internal/
│   ├── backend/
│   ├── balancer/
│   ├── config/
│   ├── health/
│   └── metrics/
├── tests/
│   └── integration_test.go
├── web/
│   ├── index.html
│   ├── styles.css
│   └── dashboard.js
├── config.json
├── go.mod
├── .gitignore
└── README.md
```

| Directory | Responsibility |
|---|---|
| `cmd/balancer/` | Main application and server lifecycle |
| `cmd/backend/` | Configurable HTTP backend simulator |
| `internal/backend/` | Backend models, pool, transport, and proxy error handling |
| `internal/balancer/` | Request routing and load balancing strategies |
| `internal/config/` | Configuration loading and validation |
| `internal/health/` | Concurrent backend health monitoring |
| `internal/metrics/` | Statistics collection and JSON metrics API |
| `web/` | Monitoring dashboard |
| `tests/` | Automated HTTP integration tests |
| `benchmarks/` | Benchmarking utilities and recorded results |

## Testing

GoBalancer includes unit tests, concurrency tests, and automated
integration tests.

### Unit Tests

Unit tests cover:

- Backend initialization and validation
- Round Robin routing
- Smooth Weighted Round Robin distribution
- Least Connections selection and tie-breaking
- Empty and unhealthy backend pools
- Configuration parsing and validation
- Proxy error handling
- Backend connection and response timeouts
- Client request cancellation
- Health check failure and recovery
- Metrics aggregation

### Concurrency Tests

Concurrency tests verify thread-safe request routing and backend health
updates during simultaneous requests.

All routing algorithms have been tested with the Go race detector.

### Integration Tests

Integration tests use real HTTP connections through temporary test
servers.

They verify:

- Equal Round Robin distribution
- Proportional Weighted Round Robin distribution
- Least Connections routing during active workloads
- Automatic failover and recovery across all three strategies
- Correct weighted distribution during partial outages
- Complete backend outage handling
- Recovery following complete backend outages
- Request body and header forwarding
- Metrics consistency

### Running Tests

```bash
go test ./...
```

Verbose integration tests:

```bash
go test -v ./tests
```

Race detector:

```bash
go test -race -count=1 ./...
```

Repeated integration testing:

```bash
go test -race -count=5 ./tests
```

### Code Coverage

Combined statement coverage across the internal Go packages was measured
at **94.8%**.

Generate a combined coverage report:

```bash
go test -count=1 -coverpkg=./internal/... \
    -coverprofile=coverage.out ./...

go tool cover -func=coverage.out
```

Generate an HTML coverage report:

```bash
go tool cover -html=coverage.out -o coverage.html
```

The combined coverage measurement includes unit and integration tests
across internal packages. Application entry points and dashboard
JavaScript are excluded from this measurement.

## Performance Benchmarks

GoBalancer was evaluated using ApacheBench and a custom mixed-workload
benchmarking script.

### Benchmark Environment

| Specification | Value |
|---|---|
| Processor | Apple M2 |
| CPU cores | 8 |
| Memory | 16 GiB |
| Operating system | macOS |
| Architecture | ARM64 |
| Go version | 1.27.4 |
| Backend servers | 3 native Go HTTP servers |
| Backend communication | Localhost |
| Benchmarking tool | ApacheBench 2.3 |
| HTTP keep-alive | Enabled |

### Throughput Results

All values represent measured requests per second.

| Concurrent Requests | Total Requests | Round Robin | Weighted RR | Least Connections |
|---:|---:|---:|---:|---:|
| 10 | 1,000 | **10,017.73** | 9,321.75 | 9,176.08 |
| 50 | 5,000 | 15,254.09 | 14,526.86 | **15,920.37** |
| 100 | 10,000 | 16,008.40 | 14,752.83 | **16,872.63** |
| 200 | 20,000 | 14,784.51 | 13,907.33 | **15,032.00** |

Across these 12 benchmark configurations, GoBalancer completed
108,000 requests with zero reported failures.

### P95 Latency

All values are measured in milliseconds.

| Concurrency | Round Robin | Weighted RR | Least Connections |
|---:|---:|---:|---:|
| 10 | 2 | 2 | 2 |
| 50 | 6 | 7 | 5 |
| 100 | 11 | 12 | 9 |
| 200 | 20 | 20 | 23 |

### P99 Latency

All values are measured in milliseconds.

| Concurrency | Round Robin | Weighted RR | Least Connections |
|---:|---:|---:|---:|
| 10 | 3 | 4 | 3 |
| 50 | 16 | 17 | 16 |
| 100 | 28 | 28 | 23 |
| 200 | 48 | 37 | 40 |

### Mixed-Workload Benchmark

A separate benchmark evaluated the routing strategies using requests
with different simulated processing durations.

Each algorithm processed:

- 2,000 total requests
- 50 concurrent workers
- 80% fast requests with a 10 ms processing delay
- 20% slow requests with a 100 ms processing delay

| Metric | Round Robin | Weighted RR | Least Connections |
|---|---:|---:|---:|
| Requests/sec | 1,619.98 | **1,673.60** | 1,630.91 |
| Mean latency | 29.85 ms | **29.36 ms** | 29.95 ms |
| P95 latency | 101.13 ms | **100.96 ms** | 101.74 ms |
| P99 latency | 103.28 ms | **101.74 ms** | 102.76 ms |
| Failed requests | 0 | 0 | 0 |

### Mixed-Workload Traffic Distribution

| Algorithm | Backend 1 | Backend 2 | Backend 3 |
|---|---:|---:|---:|
| Round Robin | 667 | 667 | 666 |
| Weighted RR | 1,143 | 571 | 286 |
| Least Connections | 694 | 625 | 681 |

The results demonstrate equal, proportional, and dynamic request
distribution according to the respective routing strategies.

### Benchmark Observations

- Round Robin achieved the highest throughput under light workloads.
- Least Connections achieved the highest throughput at concurrency
  levels of 50, 100, and 200.
- Weighted Round Robin maintained its configured traffic proportions
  and achieved the highest observed mixed-workload throughput.
- All three strategies completed their benchmark workloads without
  reported failures.
- Throughput peaked at concurrency 100 in the ApacheBench experiments,
  while latency increased at concurrency 200.

These results represent short, local benchmark runs rather than
guaranteed production performance. Additional repeated experiments,
remote clients, and resource-intensive backend workloads would provide
a more comprehensive performance evaluation.

### Reproducing the Benchmarks

Start all three backend servers and GoBalancer using the desired
routing strategy.

Warm up the application:

```bash
ab -k -l -n 500 -c 10 http://127.0.0.1:8080/
```

Run the ApacheBench workloads:

```bash
ab -k -l -n 1000 -c 10 http://127.0.0.1:8080/
ab -k -l -n 5000 -c 50 http://127.0.0.1:8080/
ab -k -l -n 10000 -c 100 http://127.0.0.1:8080/
ab -k -l -n 20000 -c 200 http://127.0.0.1:8080/
```

Run the mixed-workload benchmark:

```bash
python3 benchmarks/mixed_workload.py
```

Repeat these experiments for each routing strategy.

Raw benchmark outputs are available in
[`benchmarks/results/`](benchmarks/results/).

## Development Commands

```bash
go fmt ./...
go mod tidy
go build ./...
go vet ./...
go test -race -count=1 ./...
```

## Limitations and Future Improvements

GoBalancer is an educational implementation of a Layer 7 load balancer,
rather than a production replacement for established networking
infrastructure.

Potential future improvements include:

- TLS termination and HTTPS support
- Dynamic configuration reloading
- Backend registration and deregistration at runtime
- Passive health checking
- Configurable retry policies
- Circuit breakers
- Rate limiting
- Session persistence
- Administrative authentication
- Persistent monitoring statistics
- Prometheus and Grafana integration
- Containerized deployment
- Distributed benchmarking and performance profiling

## Team Contributions

### Syed Muhammad Huzaifa Alam — Core Load Balancing Engine

- Backend model and thread-safe backend pool
- HTTP reverse proxy
- Round Robin
- Smooth Weighted Round Robin
- Least Connections
- Configuration loading and validation
- HTTP transport and proxy error handling
- Graceful shutdown
- Routing algorithms and concurrency tests
- System integration
- Automated integration testing
- Performance benchmarking

Development branch: `load-balancing-engine`

### Safwan Asif — Reliability and Monitoring

- Configurable backend HTTP server
- Concurrent periodic health checks
- Automatic failure detection and recovery
- JSON metrics API
- Real-time monitoring dashboard
- Traffic distribution and health event visualization
- Health checker tests
- Metrics tests

Development branch: `feature/monitoring`

### System Integration

Both subsystems were combined and verified through manual testing,
automated integration tests, race detection, and performance
benchmarking.

Integration branch: `system-integration`

## Technologies

- Go
- Go standard networking and concurrency libraries
- HTML5
- CSS3
- JavaScript
- JSON
- ApacheBench
- Python 3 (benchmarking utility)
- Git and GitHub

## Academic Information

- **Institution:** University of Arizona
- **Course:** CSC 372 — Programming Languages
- **Semester:** Fall 2026
- **Project:** Concurrent Layer 7 HTTP Load Balancer
- **Primary Programming Language:** Go