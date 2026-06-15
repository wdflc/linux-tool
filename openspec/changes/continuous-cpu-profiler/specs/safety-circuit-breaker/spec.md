## ADDED Requirements

### Requirement: perf availability check
The daemon SHALL verify perf tools are available on startup and periodically.

#### Scenario: perf not found
- **WHEN** the daemon starts and `perf --version` fails
- **THEN** the daemon SHALL log a fatal error and exit with code 3
- **THEN** the systemd service SHALL be in failed state

### Requirement: Permission detection
The daemon SHALL detect and report insufficient perf permissions.

#### Scenario: perf_event_paranoid check
- **WHEN** `/proc/sys/kernel/perf_event_paranoid` is >= 2 (or > 1 on older kernels)
- **THEN** the daemon SHALL check for `CAP_PERFMON` capability
- **THEN** if no capability, SHALL log: "perf_event_paranoid=2 requires CAP_PERFMON or sysctl -w kernel.perf_event_paranoid=1"

#### Scenario: Fallback to --per-thread mode
- **WHEN** system-wide profiling is not permitted
- **THEN** the daemon SHALL attempt `perf record -F 99 -g --per-thread` sampling all processes
- **THEN** the daemon SHALL log a warning that system-wide mode is unavailable

### Requirement: Resource usage guard
The daemon SHALL monitor its own resource consumption and self-limit.

#### Scenario: CPU usage throttle
- **WHEN** the daemon's CPU usage exceeds 5% for more than 60 seconds
- **THEN** the daemon SHALL reduce sampling frequency by half
- **THEN** the daemon SHALL log "CPU usage too high, reducing sampling frequency"
- **THEN** metric `c4p_throttle_active` SHALL be set to 1

#### Scenario: CPU usage recovery
- **WHEN** the daemon's CPU usage is below 3% for 300 seconds after throttling
- **THEN** the daemon SHALL restore sampling frequency to the configured value
- **THEN** metric `c4p_throttle_active` SHALL be set to 0

### Requirement: Panic recovery
The daemon SHALL automatically recover from unexpected crashes or hangs.

#### Scenario: Systemd auto-restart
- **WHEN** the daemon process exits unexpectedly (non-zero exit code)
- **THEN** systemd Restart=on-failure SHALL restart the daemon
- **THEN** on restart, the daemon SHALL recover any intact data from the storage directory

#### Scenario: Stale lock cleanup
- **WHEN** the daemon starts and finds a stale PID file
- **THEN** the daemon SHALL check if the PID is actually alive
- **THEN** if the PID is dead, SHALL remove the stale PID file and proceed with startup
- **THEN** if the PID is alive, SHALL exit with "another instance is already running"
