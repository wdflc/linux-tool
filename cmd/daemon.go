package cmd

import (
	"github.com/spf13/cobra"
	"github.com/yunzhimianshi/c4p/pkg/config"
	"github.com/yunzhimianshi/c4p/pkg/daemon"
	"github.com/yunzhimianshi/c4p/pkg/log"
)

// daemonCmd runs the c4p daemon in the foreground.
// This is NOT called directly by users — it is invoked by systemd.
var daemonCmd = &cobra.Command{
	Use:    "daemon",
	Short:  "Run the c4p daemon (used internally by systemd)",
	Long:   `Start the c4p daemon process. This command is used by the systemd service unit.`,
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load config
		cfg, err := config.LoadConfig(viperFromFlags())
		if err != nil {
			return err
		}

		// Initialize logger
		logger := log.New(log.ParseLevel(cfg.LogLevel))

		// Create and run daemon
		d, err := daemon.New(cfg, logger)
		if err != nil {
			logger.Fatal("failed to create daemon", "error", err.Error())
			return err
		}

		return d.Run()
	},
}
