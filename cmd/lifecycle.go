package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yunzhimianshi/c4p/pkg/daemon"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install systemd service and start c4p daemon",
	Long: `Install c4p as a systemd service, enable it to start on boot,
and start the daemon immediately.

Requires root privileges (run with sudo).

The service file is written to /etc/systemd/system/c4p.service.
Data directory: /var/lib/c4p/
Log directory:  /var/log/c4p/`,
	RunE: func(cmd *cobra.Command, args []string) error {
		binaryPath, err := daemon.BinaryPath()
		if err != nil {
			return fmt.Errorf("cannot determine binary path: %w", err)
		}

		sm := daemon.NewServiceManager(binaryPath, "/var/lib/c4p", "/var/log/c4p")
		if err := sm.Install(); err != nil {
			return err
		}

		fmt.Println("c4p installed and started successfully.")
		fmt.Println("  Service:  c4p.service (systemd)")
		fmt.Println("  Data dir: /var/lib/c4p/")
		fmt.Println("  Log dir:  /var/log/c4p/")
		return nil
	},
}

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Stop and remove c4p systemd service",
	Long: `Stop the c4p daemon, disable the systemd service, and remove
the service unit file.

Data and log directories are preserved unless --purge-data is specified.

Requires root privileges (run with sudo).`,
	RunE: func(cmd *cobra.Command, args []string) error {
		purgeData, _ := cmd.Flags().GetBool("purge-data")
		binaryPath, _ := daemon.BinaryPath()
		sm := daemon.NewServiceManager(binaryPath, "/var/lib/c4p", "/var/log/c4p")
		return sm.Uninstall(purgeData)
	},
}

func init() {
	uninstallCmd.Flags().Bool("purge-data", false, "Remove all data and log directories")
}

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the c4p daemon via systemd",
	RunE: func(cmd *cobra.Command, args []string) error {
		binaryPath, _ := daemon.BinaryPath()
		sm := daemon.NewServiceManager(binaryPath, "/var/lib/c4p", "/var/log/c4p")
		return sm.Start()
	},
}

var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the c4p daemon via systemd",
	RunE: func(cmd *cobra.Command, args []string) error {
		binaryPath, _ := daemon.BinaryPath()
		sm := daemon.NewServiceManager(binaryPath, "/var/lib/c4p", "/var/log/c4p")
		return sm.Stop()
	},
}

var restartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart the c4p daemon via systemd",
	RunE: func(cmd *cobra.Command, args []string) error {
		binaryPath, _ := daemon.BinaryPath()
		sm := daemon.NewServiceManager(binaryPath, "/var/lib/c4p", "/var/log/c4p")
		return sm.Restart()
	},
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show c4p daemon status and stats",
	RunE: func(cmd *cobra.Command, args []string) error {
		binaryPath, _ := daemon.BinaryPath()
		sm := daemon.NewServiceManager(binaryPath, "/var/lib/c4p", "/var/log/c4p")

		svcStatus, _ := sm.Status()
		installed := sm.ServiceExists()

		fmt.Println("c4p Daemon Status")
		fmt.Println("==================")
		fmt.Printf("Service installed: %v\n", installed)
		fmt.Printf("Service status:    %s\n", svcStatus)
		if installed {
			fmt.Printf("Service file:      %s\n", sm.ActiveServiceFile())
		}

		// Try to show data dir stats if it exists
		if fi, err := os.Stat("/var/lib/c4p"); err == nil {
			fmt.Printf("Data dir:          /var/lib/c4p/ (%s used)\n", formatDiskUsage(fi))
		} else {
			fmt.Println("Data dir:          /var/lib/c4p/ (not created yet)")
		}
		return nil
	},
}

func formatDiskUsage(fi os.FileInfo) string {
	if fi.IsDir() {
		return ""
	}
	return fmt.Sprintf("%d bytes", fi.Size())
}
