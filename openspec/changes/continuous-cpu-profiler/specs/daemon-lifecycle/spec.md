## ADDED Requirements

### Requirement: Install as systemd service
The tool SHALL provide an install command that registers itself as a systemd system service.

#### Scenario: Successful installation
- **WHEN** user runs `c4p install`
- **THEN** a systemd service file SHALL be created at `/etc/systemd/system/c4p.service`
- **THEN** the service SHALL be enabled for auto-start on boot
- **THEN** the service SHALL be started immediately

#### Scenario: Installation without root
- **WHEN** user runs `c4p install` without sufficient privileges
- **THEN** the tool SHALL exit with a clear error message indicating root/sudo is required

### Requirement: Start and stop service
The tool SHALL provide `start` and `stop` commands to manage the daemon.

#### Scenario: Start daemon
- **WHEN** user runs `c4p start`
- **THEN** systemctl start SHALL be invoked for the c4p service
- **THEN** the tool SHALL wait and verify the service is active

#### Scenario: Stop daemon
- **WHEN** user runs `c4p stop`
- **THEN** systemctl stop SHALL be invoked for the c4p service
- **THEN** the tool SHALL wait and verify the service is stopped

### Requirement: Uninstall cleanly
The tool SHALL provide an uninstall command that removes all traces.

#### Scenario: Full uninstallation
- **WHEN** user runs `c4p uninstall`
- **THEN** the daemon SHALL be stopped
- **THEN** the systemd service SHALL be disabled and removed
- **THEN** the data directory SHALL be preserved unless `--purge-data` flag is set

### Requirement: Status reporting
The tool SHALL provide a `status` command showing daemon health.

#### Scenario: Check running status
- **WHEN** user runs `c4p status`
- **THEN** the tool SHALL display: running state, uptime, current disk usage, sampling frequency, last sample timestamp

#### Scenario: Daemon not running
- **WHEN** user runs `c4p status` and the daemon is not running
- **THEN** the tool SHALL display "Daemon: stopped" with exit code 1
