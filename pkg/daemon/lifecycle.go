package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ServiceManager manages the systemd service lifecycle.
type ServiceManager struct {
	serviceName string
	servicePath string
	binaryPath  string
	dataDir     string
	logDir      string
}

// NewServiceManager creates a new ServiceManager.
func NewServiceManager(binaryPath, dataDir, logDir string) *ServiceManager {
	return &ServiceManager{
		serviceName: "c4p",
		servicePath: "/etc/systemd/system/c4p.service",
		binaryPath:  binaryPath,
		dataDir:     dataDir,
		logDir:      logDir,
	}
}

// UnitTemplate returns the systemd service unit file content.
func (s *ServiceManager) UnitTemplate() string {
	return fmt.Sprintf(`[Unit]
Description=Continuous CPU Profiler (c4p)
Documentation=https://github.com/yunzhimianshi/c4p
After=network.target

[Service]
Type=simple
ExecStart=%s daemon
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
RestartSec=5
LimitNOFILE=65536
LimitMEMLOCK=infinity
Environment=C4P_DATA_DIR=%s
Environment=C4P_LOG_DIR=%s

[Install]
WantedBy=multi-user.target
`, s.binaryPath, s.dataDir, s.logDir)
}

// Install installs the systemd service.
func (s *ServiceManager) Install() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("installation requires root privileges (run with sudo)")
	}

	// Write service file
	content := s.UnitTemplate()
	if err := os.WriteFile(s.servicePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write service file: %w", err)
	}

	// Create data and log directories
	for _, dir := range []string{s.dataDir, s.logDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Enable and start
	cmds := [][]string{
		{"systemctl", "daemon-reload"},
		{"systemctl", "enable", s.serviceName},
		{"systemctl", "start", s.serviceName},
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("'%s' failed: %w", strings.Join(args, " "), err)
		}
	}
	return nil
}

// Uninstall removes the systemd service.
func (s *ServiceManager) Uninstall(purgeData bool) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("uninstallation requires root privileges (run with sudo)")
	}

	// Stop and disable
	cmds := [][]string{
		{"systemctl", "stop", s.serviceName},
		{"systemctl", "disable", s.serviceName},
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stderr = os.Stderr
		_ = cmd.Run() // Best-effort
	}

	// Remove service file
	os.Remove(s.servicePath)

	// Reload systemd
	exec.Command("systemctl", "daemon-reload").Run()

	// Purge data if requested
	if purgeData {
		for _, dir := range []string{s.dataDir, s.logDir} {
			os.RemoveAll(dir)
		}
	}
	return nil
}

// Start starts the service.
func (s *ServiceManager) Start() error {
	cmd := exec.Command("systemctl", "start", s.serviceName)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Stop stops the service.
func (s *ServiceManager) Stop() error {
	cmd := exec.Command("systemctl", "stop", s.serviceName)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Restart restarts the service.
func (s *ServiceManager) Restart() error {
	cmd := exec.Command("systemctl", "restart", s.serviceName)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// Status returns the service status.
func (s *ServiceManager) Status() (string, error) {
	cmd := exec.Command("systemctl", "is-active", s.serviceName)
	output, err := cmd.Output()
	if err != nil {
		// If service is not running, systemctl returns non-zero exit code
		return "inactive", nil
	}
	return strings.TrimSpace(string(output)), nil
}

// ServiceExists checks if the service file exists.
func (s *ServiceManager) ServiceExists() bool {
	_, err := os.Stat(s.servicePath)
	return err == nil
}

// ActiveServiceFile returns the path to the active service file.
func (s *ServiceManager) ActiveServiceFile() string {
	return s.servicePath
}

// BinaryPath returns the path to the current binary.
func BinaryPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Abs(exe)
}
