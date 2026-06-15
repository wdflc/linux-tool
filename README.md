# c4p — Continuous CPU Profiler

**c4p** (Continuous CPU Profiler) is a production-grade Linux tool that runs `perf`
in the background 24/7, maintaining a ring buffer of CPU sampling data on disk.
When performance issues occur, you can export data for any point in time and
generate flamegraphs immediately — like a "black box" for CPU profiling.

## Architecture

```
┌─────────────────┐     ┌──────────────────┐     ┌─────────────────┐
│  c4p daemon     │     │  Storage (ring)   │     │  CLI tools       │
│                 │     │                  │     │                  │
│  ┌───────────┐  │     │  /var/lib/c4p/   │     │  c4p status      │
│  │ Sampler   │──┼────▶│  ├─ 2024-01-01/  │     │  c4p export list │
│  │ (perf)    │  │     │  │ ├─ 100000.perf │     │  c4p export get  │
│  └───────────┘  │     │  │ ├─ 100010.perf │     │  c4p flamegraph  │
│                 │     │  │ └─ ...         │     │                  │
│  ┌───────────┐  │     │  ├─ 2024-01-02/  │     │  c4p install     │
│  │ Metrics   │  │     │  └─ ...          │     │  c4p uninstall   │
│  │ :9877     │  │     │                  │     │                  │
│  └───────────┘  │     │  max: 5GB        │     │                  │
└─────────────────┘     │  retention: 7d   │     └─────────────────┘
                        └──────────────────┘
```

## Quick Start

### Install

```bash
# 1. Build
make build

# 2. Install as systemd service (root)
sudo make install
# Or manually: sudo c4p install
```

### Usage

```bash
# Check status
c4p status

# List available snapshots
c4p export list --latest 10

# Export data for a specific time (when CPU spiked)
c4p export get "2024-01-01T10:35:00Z" --output /tmp/crash.perf.data --flamegraph

# Or generate a flamegraph from an existing perf.data
c4p flamegraph --input /tmp/crash.perf.data --output /tmp/flame.svg
```

### Configuration

Config file: `/etc/c4p/config.yaml` (or `C4P_*` env vars, or CLI flags)

```yaml
data-dir: /var/lib/c4p          # Sampling data storage
listen: 127.0.0.1:9877          # Metrics HTTP server
freq: 99                        # Sampling frequency (Hz)
cycle: 10s                      # Per-sampling cycle duration
max-disk: 5120                  # Max disk usage (MB)
retention: 7                    # Data retention (days)
log-level: info                 # Log level
log-dir: /var/log/c4p           # Log directory
```

## Requirements

- **Linux kernel 4.9+** (for perf_event_open)
- **perf** tools (`apt install linux-tools-common` or equivalent)
- **FlameGraph** scripts (optional, for flamegraph generation):
  ```bash
  git clone https://github.com/brendangregg/FlameGraph /opt/FlameGraph
  ```
- **Go 1.22+** (for building from source)

## Commands

| Command | Description |
|---------|-------------|
| `c4p daemon` | Start the daemon (managed by systemd) |
| `c4p install` | Install as systemd service |
| `c4p uninstall` | Remove systemd service |
| `c4p start\|stop\|restart` | Service lifecycle management |
| `c4p status` | Daemon health and status |
| `c4p export list` | List available snapshots |
| `c4p export get <time>` | Export snapshot by time point |
| `c4p flamegraph` | Generate SVG flamegraph from perf.data |

## Production Deployment

1. Build on a build server, deploy the single binary
2. Run `c4p install` to register as systemd service
3. The daemon auto-starts, begins sampling immediately
4. Integrate with Prometheus: scrape `http://localhost:9877/metrics`
5. Set up alerting on `c4p_throttle_active` or disk usage

### Security

- Runs as a regular user with `CAP_PERFMON` capability (recommended)
- Or `sysctl -w kernel.perf_event_paranoid=1` for system-wide profiling
- HTTP server binds to localhost only by default
- No external network access required

## License

MIT
