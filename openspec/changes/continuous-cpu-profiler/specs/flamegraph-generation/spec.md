## ADDED Requirements

### Requirement: Perf script to folded stack
The tool SHALL convert perf.data to folded stack format as input for FlameGraph.

#### Scenario: Generate folded stacks
- **WHEN** user runs `c4p flamegraph --input /tmp/issue.perf.data --output /tmp/flame.svg`
- **THEN** the tool SHALL run `perf script -i /tmp/issue.perf.data` to generate the trace
- **THEN** the tool SHALL pipe the output through `stackcollapse-perf.pl` to produce folded stacks
- **THEN** the tool SHALL pipe through `flamegraph.pl` to produce `/tmp/flame.svg`

### Requirement: Configurable FlameGraph path
The path to FlameGraph scripts SHALL be configurable.

#### Scenario: Custom FlameGraph directory
- **WHEN** the user sets `--flamegraph-dir /opt/FlameGraph` or `C4P_FLAMEGRAPH_DIR` env var
- **THEN** the tool SHALL use `/opt/FlameGraph/stackcollapse-perf.pl` and `/opt/FlameGraph/flamegraph.pl`

#### Scenario: Default bundled path
- **WHEN** no FlameGraph path is configured
- **THEN** the tool SHALL search for FlameGraph scripts in `/usr/local/FlameGraph` and `/opt/FlameGraph`
- **THEN** if not found, SHALL print an error with installation instructions

### Requirement: FlameGraph customization
The tool SHALL support passing common FlameGraph options.

#### Scenario: Title and width
- **WHEN** user runs `c4p flamegraph --input x.perf.data --title "CPU Profile - $(date)" --width 1200`
- **THEN** `--title` and `--width` SHALL be passed to flamegraph.pl

#### Scenario: Color palette selection
- **WHEN** user runs `c4p flamegraph --colors java`
- **THEN** `--colors java` SHALL be passed to flamegraph.pl
- **THEN** other valid options include: `hot`, `mem`, `io`, `wakeup`, `chain`

### Requirement: Export with auto-flamegraph
The export command SHALL support an `--flamegraph` flag that generates the SVG in one step.

#### Scenario: Export and generate in one command
- **WHEN** user runs `c4p export get "10:35:00" --flamegraph`
- **THEN** the tool SHALL export the snapshot AND generate the flamegraph SVG
- **THEN** the SVG file SHALL be saved alongside the perf.data export
