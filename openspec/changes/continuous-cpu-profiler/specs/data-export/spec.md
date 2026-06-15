## ADDED Requirements

### Requirement: List available snapshots
The export CLI SHALL support listing available sampling data within a time range.

#### Scenario: List snapshots by time range
- **WHEN** user runs `c4p export list --since "2024-01-01T10:00:00" --until "2024-01-01T11:00:00"`
- **THEN** the tool SHALL display a table of matching snapshots with: timestamp, file size, CPU count, sample count

#### Scenario: List latest N snapshots
- **WHEN** user runs `c4p export list --latest 10`
- **THEN** the tool SHALL display the 10 most recent sampling snapshots

### Requirement: Export by time point
The tool SHALL export the perf.data file closest to a specified time point.

#### Scenario: Export nearest snapshot
- **WHEN** user runs `c4p export get "2024-01-01T10:35:00" --output /tmp/issue.perf.data`
- **THEN** the tool SHALL find the snapshot closest to 10:35:00
- **THEN** the snapshot SHALL be copied to `/tmp/issue.perf.data`

#### Scenario: Export time range
- **WHEN** user runs `c4p export get --from "10:30:00" --to "10:40:00" --output /tmp/range/`
- **THEN** all snapshots within the time range SHALL be copied to the output directory

### Requirement: Export with metadata
The exported file SHALL include metadata about the snapshot.

#### Scenario: Metadata sidecar
- **WHEN** exporting a snapshot with `--with-meta` flag
- **THEN** a `.meta.json` sidecar file SHALL be created alongside the perf.data
- **THEN** the metadata SHALL include: original timestamp, hostname, sampling duration, perf frequency, kernel version

### Requirement: Remote export (pull mode from daemon)
The daemon SHALL expose a lightweight HTTP endpoint for remote data query and export.

#### Scenario: Query available range
- **WHEN** user runs `c4p export list --remote http://host:9877`
- **THEN** the tool SHALL make an HTTP GET request to the daemon's API
- **THEN** the daemon SHALL return JSON with available time ranges and snapshot metadata

#### Scenario: Export via HTTP
- **WHEN** user runs `c4p export get "10:35:00" --remote http://host:9877 --output ./data/`
- **THEN** the daemon SHALL stream the perf.data file over HTTP
- **THEN** the client SHALL save it to the specified output path
