## ADDED Requirements

### Requirement: Periodic perf sampling
The daemon SHALL execute `perf record` at a configurable interval with a ring buffer data management strategy.

#### Scenario: Default sampling cycle
- **WHEN** the daemon starts with default configuration (99Hz, 10s per cycle)
- **THEN** it SHALL invoke `perf record -F 99 -a -g -- sleep 10` every 10 seconds
- **THEN** the resulting perf.data file SHALL be saved with a timestamped filename

#### Scenario: Configurable frequency
- **WHEN** the user sets `--freq 199` in the configuration
- **THEN** the daemon SHALL use `perf record -F 199` for all sampling cycles

#### Scenario: Configurable cycle duration
- **WHEN** the user sets `--cycle 30` in the configuration
- **THEN** each perf record cycle SHALL last 30 seconds

### Requirement: Graceful subprocess management
The daemon SHALL properly manage perf subprocess lifecycles, handling crashes and timeouts.

#### Scenario: perf process crashes
- **WHEN** a perf subprocess exits with non-zero code
- **THEN** the daemon SHALL log the error with exit code and stderr output
- **THEN** the daemon SHALL continue to the next sampling cycle after a backoff delay

#### Scenario: perf process hangs
- **WHEN** a perf subprocess exceeds the cycle duration by 2x timeout
- **THEN** the daemon SHALL send SIGTERM to the perf process
- **THEN** if the process does not exit within 5 seconds, SHALL send SIGKILL

### Requirement: Call stack sampling
The perf invocation SHALL capture call graph information for flamegraph generation.

#### Scenario: Frame pointer mode (default)
- **WHEN** running on systems with frame pointers enabled
- **THEN** the daemon SHALL use `--call-graph fp` by default

#### Scenario: DWARF mode fallback
- **WHEN** frame pointers are not available (detected via `/proc/sys/kernel/perf_event_paranoid`)
- **THEN** the daemon SHALL fall back to `--call-graph dwarf`

### Requirement: CPU event filtering
The daemon SHALL support filtering sampling to specific CPUs.

#### Scenario: Target specific CPUs
- **WHEN** the user sets `--cpus 0-3,7` in the configuration
- **THEN** the daemon SHALL pass `--cpu 0-3,7` to perf record
