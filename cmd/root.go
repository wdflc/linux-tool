package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "c4p",
	Short: "c4p — Continuous CPU Profiler",
	Long: `c4p (Continuous CPU Profiler) is a Linux daemon that runs perf in the
background 24x7, continuously sampling CPU call stacks into a ring buffer.
You can retroactively export perf.data from any point in time and generate
flame graphs to identify the root cause of CPU hotspots.

  deploy:
    c4p install          # install systemd service + start
    c4p status           # check daemon status

  time-travel export:
    c4p export list --latest 20
    c4p export get "14:30:22" --flamegraph

  analyze:
    c4p flamegraph --input perf.data --output flame.svg
	`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default /etc/c4p/c4p.yaml)")

	// Add subcommands
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(restartCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(daemonCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(flamegraphCmd)
}
