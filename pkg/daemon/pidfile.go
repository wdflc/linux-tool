package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const pidFileName = "c4p.pid"

// PidFile manages a PID file for single-instance enforcement.
type PidFile struct {
	path string
	file *os.File
}

// NewPidFile creates a new PidFile manager.
func NewPidFile(dir string) *PidFile {
	return &PidFile{path: filepath.Join(dir, pidFileName)}
}

// Lock attempts to acquire the PID file lock.
// Returns an error if another instance is already running.
func (p *PidFile) Lock() error {
	// Ensure directory exists
	os.MkdirAll(filepath.Dir(p.path), 0755)

	// Check for existing PID file
	if data, err := os.ReadFile(p.path); err == nil {
		pidStr := strings.TrimSpace(string(data))
		if pid, err := strconv.Atoi(pidStr); err == nil {
			alive, _ := processExists(pid)
			if alive {
				return fmt.Errorf("another instance is already running (PID %d)", pid)
			}
		}
		// Stale PID file, remove it
		os.Remove(p.path)
	}

	// Write our PID
	pid := os.Getpid()
	f, err := os.OpenFile(p.path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to create PID file: %w", err)
	}
	if _, err := fmt.Fprintf(f, "%d", pid); err != nil {
		f.Close()
		return fmt.Errorf("failed to write PID file: %w", err)
	}
	p.file = f
	return nil
}

// Unlock removes the PID file.
func (p *PidFile) Unlock() error {
	if p.file != nil {
		p.file.Close()
	}
	return os.Remove(p.path)
}

// processExists checks if a process with the given PID is running.
func processExists(pid int) (bool, error) {
	_, err := os.Stat(filepath.Join("/proc", strconv.Itoa(pid)))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
