## ADDED Requirements

### Requirement: Ring buffer directory structure
The daemon SHALL maintain a ring buffer style directory structure for sampling data.

#### Scenario: Organized storage layout
- **WHEN** the daemon stores sampling data
- **THEN** data SHALL be organized as `<data-dir>/<YYYY-MM-DD>/<HHMMSS>.perf.data`
- **THEN** an index file SHALL be maintained mapping timestamps to file paths

### Requirement: Capacity-based eviction
The daemon SHALL evict oldest data when total storage exceeds the configured limit.

#### Scenario: Evict oldest on capacity reached
- **WHEN** total data directory size exceeds `--max-disk 5120` (MB, default 5GB)
- **THEN** the daemon SHALL delete the oldest day directory
- **THEN** the daemon SHALL continue to check and evict until under 80% of the limit

#### Scenario: No eviction below threshold
- **WHEN** total data directory size is below the configured limit
- **THEN** no data SHALL be evicted

### Requirement: Time-based retention
The daemon SHALL support a maximum retention period configuration.

#### Scenario: Retention policy enforcement
- **WHEN** the user sets `--retention 7` (days)
- **THEN** any data older than 7 days SHALL be evicted regardless of disk usage
- **THEN** eviction SHALL run as part of the post-sampling cleanup cycle

### Requirement: Configurable data directory
The data storage path SHALL be configurable.

#### Scenario: Custom data directory
- **WHEN** the user sets `--data-dir /mnt/ssd/c4p-data`
- **THEN** all sampling data SHALL be stored under `/mnt/ssd/c4p-data`
- **THEN** the directory SHALL be created automatically if it does not exist

### Requirement: Graceful disk-full handling
The daemon SHALL handle disk-full scenarios without data corruption.

#### Scenario: Write failure on full disk
- **WHEN** perf.data write fails due to ENOSPC
- **THEN** the daemon SHALL immediately trigger emergency eviction
- **THEN** if eviction frees enough space, retry the write
- **THEN** if eviction fails, skip this cycle and log a critical alert
