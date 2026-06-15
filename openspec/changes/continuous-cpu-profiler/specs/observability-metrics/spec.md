## ADDED Requirements

### Requirement: Prometheus metrics endpoint
The daemon SHALL expose an HTTP endpoint at `/metrics` in Prometheus text format.

#### Scenario: Metrics endpoint response
- **WHEN** a Prometheus scraper or user curls `http://localhost:9877/metrics`
- **THEN** the endpoint SHALL return HTTP 200 with `Content-Type: text/plain; version=0.0.4`
- **THEN** the response SHALL include all registered metrics

### Requirement: Sampling metrics
The daemon SHALL expose metrics about the sampling engine operation.

#### Scenario: Sampling cycle counter
- **WHEN** the daemon has completed N sampling cycles
- **THEN** metric `c4p_sampling_cycles_total` SHALL equal N with a `status` label (success/failed)

#### Scenario: Sampling duration histogram
- **WHEN** each sampling cycle completes
- **THEN** metric `c4p_sampling_duration_seconds` histogram SHALL record the wall-clock duration
- **THEN** buckets SHALL be configured from 1s to 120s

#### Scenario: Last sample timestamp
- **WHEN** queried
- **THEN** metric `c4p_last_sample_timestamp_seconds` SHALL return the Unix timestamp of the most recent completed sample

### Requirement: Storage metrics
The daemon SHALL expose metrics about storage usage.

#### Scenario: Disk usage gauge
- **WHEN** queried
- **THEN** metric `c4p_disk_usage_bytes` SHALL report total bytes used by the data directory
- **THEN** metric `c4p_disk_available_bytes` SHALL report bytes available on the filesystem

#### Scenario: File count gauge
- **WHEN** queried
- **THEN** metric `c4p_data_files_total` SHALL report the total number of perf.data files stored

### Requirement: Health check endpoint
The daemon SHALL expose a health check endpoint.

#### Scenario: Healthy daemon
- **WHEN** the daemon is running and sampling normally
- **THEN** `GET /health` SHALL return HTTP 200 with JSON `{"status":"ok","uptime_seconds":N}`

#### Scenario: Degraded daemon
- **WHEN** the daemon is running but in a degraded state (circuit breaker active)
- **THEN** `GET /health` SHALL return HTTP 503 with JSON `{"status":"degraded","reason":"..."}`

### Requirement: Configurable listen address
The HTTP server listen address SHALL be configurable.

#### Scenario: Default listen address
- **WHEN** no address is configured
- **THEN** the daemon SHALL listen on `127.0.0.1:9877`

#### Scenario: Custom address
- **WHEN** user sets `--listen ":9877"` or `--listen "0.0.0.0:9877"`
- **THEN** the daemon SHALL listen on the specified address
