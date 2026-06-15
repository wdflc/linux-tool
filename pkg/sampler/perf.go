package sampler

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Result holds the outcome of a single sampling cycle.
type Result struct {
	Duration    time.Duration
	OutputFile  string
	Success     bool
	ExitCode    int
	Error       string
	CycleNumber int64
}

// PerfRunner manages a perf record subprocess.
type PerfRunner struct {
	args        []string
	outputDir   string
	timeout     time.Duration
	debugWriter func(string, ...interface{})
}

// NewPerfRunner creates a new PerfRunner.
func NewPerfRunner(args []string, outputDir string, cycleDur time.Duration, debug func(string, ...interface{})) *PerfRunner {
	return &PerfRunner{
		args:        args,
		outputDir:   outputDir,
		timeout:     cycleDur * 2, // 2x cycle duration before kill
		debugWriter: debug,
	}
}

// RunOnce executes a single perf record cycle.
func (p *PerfRunner) RunOnce(ctx context.Context, cycleNum int64) *Result {
	start := time.Now()
	timestamp := start.UTC().Format("150405.000")

	// Create output path: <outputDir>/YYYY-MM-DD/HHMMSS.mmm.perf.data
	dateDir := start.UTC().Format("2006-01-02")
	outDir := filepath.Join(p.outputDir, dateDir)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return &Result{
			Success: false, Error: fmt.Sprintf("mkdir failed: %v", err),
			CycleNumber: cycleNum,
		}
	}

	outFile := filepath.Join(outDir, timestamp+".perf.data")

	// Build perf args: record -o <outFile> ...
	perfArgs := make([]string, 0, len(p.args)+2)
	perfArgs = append(perfArgs, p.args...)
	// Insert -o before the record arg
	actualArgs := []string{"record", "-o", outFile}
	for _, a := range p.args {
		if a == "record" || a == "record" {
			continue
		}
		actualArgs = append(actualArgs, a)
	}

	if p.debugWriter != nil {
		p.debugWriter("running perf: perf %s", strings.Join(actualArgs, " "))
	}

	cmd := exec.CommandContext(ctx, "perf", actualArgs...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf

	if err := cmd.Start(); err != nil {
		return &Result{
			Duration: time.Since(start), Success: false,
			Error: fmt.Sprintf("perf start failed: %v", err), CycleNumber: cycleNum,
		}
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	// Wait with timeout
	select {
	case err := <-done:
		dur := time.Since(start)
		exitCode := 0
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				return &Result{
					Duration: dur, Success: false,
					ExitCode: -1, Error: fmt.Sprintf("perf wait failed: %v", err),
					CycleNumber: cycleNum,
				}
			}
		}

		if exitCode != 0 {
			return &Result{
				Duration: dur, Success: false,
				ExitCode: exitCode, Error: fmt.Sprintf("perf exited with code %d: %s", exitCode, stderrBuf.String()),
				OutputFile: outFile, CycleNumber: cycleNum,
			}
		}

		// Verify output file exists
		if fi, err := os.Stat(outFile); err != nil || fi.Size() == 0 {
			if err != nil {
				return &Result{
					Duration: dur, Success: false, Error: fmt.Sprintf("output file missing: %v", err),
					ExitCode: exitCode, CycleNumber: cycleNum,
				}
			}
			os.Remove(outFile)
			return &Result{
				Duration: dur, Success: false, Error: "output file is empty",
				ExitCode: exitCode, CycleNumber: cycleNum,
			}
		}

		return &Result{Duration: dur, Success: true, OutputFile: outFile, CycleNumber: cycleNum}

	case <-time.After(p.timeout):
		// Kill process group
		syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		time.Sleep(5 * time.Second)
		if cmd.ProcessState == nil || !cmd.ProcessState.Exited() {
			syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return &Result{
			Duration: time.Since(start), Success: false,
			Error: "perf timed out and was killed", CycleNumber: cycleNum,
		}
	}
}

// DetectCallGraphMode auto-detects the best call graph mode.
func DetectCallGraphMode() string {
	// Check if perf_event_paranoid allows perf
	data, err := os.ReadFile("/proc/sys/kernel/perf_event_paranoid")
	if err == nil {
		val, _ := strconv.Atoi(strings.TrimSpace(string(data)))
		if val >= 2 {
			return "dwarf"
		}
	}
	return "fp"
}

// CheckPerfAvailability checks if perf is available on the system.
func CheckPerfAvailability() error {
	cmd := exec.Command("perf", "--version")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("perf not found: %w", err)
	}
	version := strings.TrimSpace(string(output))
	if !strings.Contains(version, "perf") {
		return fmt.Errorf("unexpected perf output: %s", version)
	}
	return nil
}

// CheckKernelVersion checks that the kernel is recent enough.
func CheckKernelVersion() error {
	data, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		data, err = os.ReadFile("/proc/version")
		if err != nil {
			return nil // Can't determine, proceed anyway
		}
	}
	parts := strings.SplitN(strings.TrimSpace(string(data)), ".", 3)
	if len(parts) < 2 {
		return nil
	}
	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	if major < 4 || (major == 4 && minor < 9) {
		return fmt.Errorf("kernel %d.%d too old, requires 4.9+", major, minor)
	}
	return nil
}

// ReadPerfEventParanoid reads the perf_event_paranoid value.
func ReadPerfEventParanoid() (int, error) {
	data, err := os.ReadFile("/proc/sys/kernel/perf_event_paranoid")
	if err != nil {
		return -1, fmt.Errorf("cannot read perf_event_paranoid: %w", err)
	}
	val, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return -1, fmt.Errorf("invalid perf_event_paranoid value: %s", strings.TrimSpace(string(data)))
	}
	return val, nil
}
