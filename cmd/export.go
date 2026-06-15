package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/yunzhimianshi/c4p/pkg/config"
	"github.com/yunzhimianshi/c4p/pkg/export"
	"github.com/yunzhimianshi/c4p/pkg/flamegraph"
	"github.com/yunzhimianshi/c4p/pkg/storage"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export perf.data snapshots by time point or range",
	Long: `Export perf.data files from the c4p ring buffer.

  List available snapshots:
    c4p export list --latest 20
    c4p export list --since "14:00" --until "15:00"

  Export a specific time point (🎯 core feature):
    c4p export get "2026-06-15T14:30:22"
    c4p export get "14:30:22" --output /tmp/issue/
    c4p export get "14:30:22" --flamegraph --output /tmp/issue/
	`,
}

var exportListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available snapshots",
	RunE: func(cmd *cobra.Command, args []string) error {
		v := viperFromFlags()
		cfg, err := config.LoadConfig(v)
		if err != nil {
			return err
		}

		store, err := storage.New(cfg.DataDir, cfg.MaxDiskMB, cfg.RetentionDays)
		if err != nil {
			return fmt.Errorf("failed to open storage: %w", err)
		}

		latest, _ := cmd.Flags().GetInt("latest")
		since, _ := cmd.Flags().GetString("since")
		until, _ := cmd.Flags().GetString("until")

		var snaps []storage.Snapshot

		if latest > 0 {
			snaps = store.Latest(latest)
		} else if since != "" || until != "" {
			from, to, err := parseTimeRange(since, until)
			if err != nil {
				return err
			}
			snaps = store.FindByRange(from, to)
		} else {
			// Default: show latest 20
			snaps = store.Latest(20)
		}

		fmt.Println(export.FormatList(snaps))
		return nil
	},
}

var exportGetCmd = &cobra.Command{
	Use:   "get [time]",
	Short: "🎯 Export snapshot nearest to the given time point",
	Long: `Export the perf.data snapshot closest to the specified time point.
This is the core time-travel feature of c4p.

Time formats:
  "2026-06-15T14:30:22"   Full RFC3339
  "14:30:22"               Today at this time
  "2026-06-15"             First snapshot of the day

Optional: --flamegraph to generate a flamegraph SVG automatically.

Examples:
  c4p export get "14:30:22" --output /tmp/issue/
  c4p export get "14:30:22" --flamegraph --output /tmp/issue/
	`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		v := viperFromFlags()
		cfg, err := config.LoadConfig(v)
		if err != nil {
			return err
		}

		store, err := storage.New(cfg.DataDir, cfg.MaxDiskMB, cfg.RetentionDays)
		if err != nil {
			return fmt.Errorf("failed to open storage: %w", err)
		}

		// Parse the requested time
		requested, err := parseTimeInput(args[0])
		if err != nil {
			return fmt.Errorf("invalid time format: %w\nUse: \"2006-01-02T15:04:05\" or \"15:04:05\"", err)
		}

		// Find nearest snapshot
		snap := store.FindByTime(requested)
		if snap == nil {
			fmt.Println("No snapshots found in storage.")
			return nil
		}

		// Determine output path
		outputDir, _ := cmd.Flags().GetString("output")
		if outputDir == "" {
			outputDir = "."
		}
		outputPath := filepath.Join(outputDir, filepath.Base(snap.Path))

		genFlamegraph, _ := cmd.Flags().GetBool("flamegraph")
		withMeta, _ := cmd.Flags().GetBool("meta")

		// Export the snapshot
		if err := export.ExportSnapshot(*snap, outputPath, withMeta, cfg.Freq); err != nil {
			return fmt.Errorf("export failed: %w", err)
		}

		fmt.Println("Exported snapshot:")
		fmt.Printf("  Requested:  %s\n", requested.Format("2006-01-02 15:04:05"))
		fmt.Printf("  Matched:    %s (diff %s)\n",
			snap.Timestamp.Format("2006-01-02 15:04:05"),
			requested.Sub(snap.Timestamp).Round(time.Second).String())
		fmt.Printf("  Source:     %s\n", snap.Path)
		fmt.Printf("  Exported:   %s\n", outputPath)

		// Generate flamegraph if requested
		if genFlamegraph {
			svgPath := filepath.Join(outputDir, "flame.svg")
			fg := flamegraph.New(cfg.FlameGraphDir)
			if err := fg.GenerateSVG(snap.Path, svgPath,
				flamegraph.WithTitle(fmt.Sprintf("CPU Profile at %s", snap.Timestamp.Format("15:04:05"))),
			); err != nil {
				return fmt.Errorf("flamegraph generation failed: %w", err)
			}
			fmt.Printf("  Flamegraph: %s\n", svgPath)
		}

		return nil
	},
}

func init() {
	exportCmd.AddCommand(exportListCmd)
	exportCmd.AddCommand(exportGetCmd)

	exportListCmd.Flags().Int("latest", 0, "Show latest N snapshots")
	exportListCmd.Flags().String("since", "", "Start time (e.g., \"14:00\" or \"2026-06-15T14:00:00\")")
	exportListCmd.Flags().String("until", "", "End time (e.g., \"15:00\" or \"2026-06-15T15:00:00\")")

	exportGetCmd.Flags().StringP("output", "o", "", "Output directory (default: current dir)")
	exportGetCmd.Flags().BoolP("flamegraph", "f", false, "Generate flamegraph SVG")
	exportGetCmd.Flags().BoolP("meta", "m", false, "Export metadata sidecar file")
}

// parseTimeInput parses a user-provided time string into a time.Time.
// Supports: "2006-01-02T15:04:05", "15:04:05", "2006-01-02"
func parseTimeInput(s string) (time.Time, error) {
	formats := []string{
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"15:04:05",
		"2006-01-02",
	}
	now := time.Now()

	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			// For time-only formats, use today's date
			if f == "15:04:05" {
				t = time.Date(now.Year(), now.Month(), now.Day(),
					t.Hour(), t.Minute(), t.Second(), 0, time.Local)
			}
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("cannot parse %q", s)
}

// parseTimeRange parses --since/--until flag values into a time range.
func parseTimeRange(since, until string) (time.Time, time.Time, error) {
	now := time.Now()

	from := now.Add(-24 * time.Hour) // Default: 24h ago
	to := now

	if since != "" {
		t, err := parseTimeInput(since)
		if err != nil {
			return from, to, fmt.Errorf("invalid --since: %w", err)
		}
		from = t
	}
	if until != "" {
		t, err := parseTimeInput(until)
		if err != nil {
			return from, to, fmt.Errorf("invalid --until: %w", err)
		}
		to = t
	}

	return from, to, nil
}
