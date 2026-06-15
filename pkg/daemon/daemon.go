package daemon

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yunzhimianshi/c4p/pkg/breaker"
	"github.com/yunzhimianshi/c4p/pkg/config"
	"github.com/yunzhimianshi/c4p/pkg/log"
	"github.com/yunzhimianshi/c4p/pkg/metrics"
	"github.com/yunzhimianshi/c4p/pkg/sampler"
	"github.com/yunzhimianshi/c4p/pkg/storage"
)

// Daemon is the main c4p daemon process.
type Daemon struct {
	cfg      *config.Config
	logger   *log.Logger
	metrics  *metrics.Metrics
	store    *storage.Store
	sampler  *sampler.Sampler
	breaker  *breaker.CircuitBreaker
	pidFile  *PidFile
}

// New creates and initializes a new Daemon.
func New(cfg *config.Config, logger *log.Logger) (*Daemon, error) {
	// Initialize storage
	store, err := storage.New(cfg.DataDir, cfg.MaxDiskMB, cfg.RetentionDays)
	if err != nil {
		return nil, fmt.Errorf("storage init failed: %w", err)
	}

	// Initialize metrics
	m := metrics.New(cfg.ListenAddr)

	// Initialize circuit breaker
	cb := breaker.New()

	return &Daemon{
		cfg:     cfg,
		logger:  logger,
		metrics: m,
		store:   store,
		breaker: cb,
		pidFile: NewPidFile("/var/run"),
	}, nil
}

// Run starts the daemon and blocks until shutdown.
func (d *Daemon) Run() error {
	// Acquire PID file lock
	if err := d.pidFile.Lock(); err != nil {
		return fmt.Errorf("failed to acquire pid lock: %w", err)
	}
	defer d.pidFile.Unlock()

	// Verify perf availability
	if err := sampler.CheckPerfAvailability(); err != nil {
		d.metrics.IncError("perf_unavailable")
		return fmt.Errorf("perf check failed: %w", err)
	}
	d.logger.Info("perf availability check passed")

	if err := sampler.CheckKernelVersion(); err != nil {
		d.logger.Warn("kernel version check warning", "error", err.Error())
	}

	// Auto-detect call graph mode
	callGraph := sampler.DetectCallGraphMode()
	d.cfg.CallGraphMode = callGraph
	d.logger.Info("call graph mode selected", "mode", callGraph)

	// Check permissions
	paranoid, err := sampler.ReadPerfEventParanoid()
	if err != nil {
		d.logger.Warn("cannot read perf_event_paranoid", "error", err.Error())
	} else {
		d.logger.Info("perf_event_paranoid", "value", paranoid)
		if paranoid >= 2 {
			d.logger.Warn("perf_event_paranoid >= 2, system-wide profiling may be restricted",
				"value", paranoid,
				"hint", "Run: sysctl -w kernel.perf_event_paranoid=1, or use CAP_PERFMON")
			d.metrics.SetDegraded("perf_event_paranoid >= 2")
		}
	}

	// Create perf runner
	perfArgs := d.cfg.PerfArgs()
	d.logger.Info("sampler config", "freq", d.cfg.Freq, "cycle", d.cfg.CycleDuration.String())

	runner := sampler.NewPerfRunner(perfArgs, d.cfg.DataDir, d.cfg.CycleDuration,
		func(format string, args ...interface{}) {
			d.logger.Debug(fmt.Sprintf(format, args...))
		})

	// Create sampler and wire up callbacks
	d.sampler = sampler.New(runner, d.cfg.CycleDuration, d.logger)
	d.sampler.OnCycle(func(result *sampler.Result) {
		// Record metrics
		d.metrics.RecordCycle(result.Duration, result.Success)

		if result.Success {
			// Extract timestamp from file path
			ts := time.Now()
			d.store.AddSnapshot(result.OutputFile, ts, fileSize(result.OutputFile))
			d.metrics.SetHealthy()
		} else {
			d.metrics.IncError("sampling_failed")
			d.logger.Error("sampling cycle failed",
				"cycle", result.CycleNumber,
				"error", result.Error)
		}

		// Enforce storage limits after each cycle
		evicted, err := d.store.EnforceLimits()
		if err != nil {
			d.logger.Error("enforce limits failed", "error", err.Error())
		}
		if evicted > 0 {
			d.logger.Debug("evicted old snapshots", "count", evicted)
		}

		// Update storage metrics
		totalSize, fileCount := d.store.Stats()
		var avail int64 = -1
		if fi, err := os.Stat(d.cfg.DataDir); err == nil {
			// Try to get filesystem available bytes (Linux statfs)
			avail = availBytes(d.cfg.DataDir)
		}
		d.metrics.RecordStorage(totalSize, avail, fileCount)
	})

	// Start sampling
	d.sampler.Start()

	// Start metrics HTTP server
	go func() {
		d.logger.Info("metrics server starting", "addr", d.cfg.ListenAddr)
		if err := d.metrics.ListenAndServe(); err != nil {
			d.logger.Error("metrics server error", "error", err.Error())
		}
	}()

	d.logger.Info("daemon started", "pid", os.Getpid(),
		"data_dir", d.cfg.DataDir,
		"listen", d.cfg.ListenAddr)

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	sig := <-sigCh
	d.logger.Info("shutting down", "signal", sig.String())

	// Graceful shutdown
	d.sampler.Stop()
	d.metrics.Shutdown()

	d.logger.Info("daemon stopped")
	return nil
}

func fileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}

func availBytes(dir string) int64 {
	// On Linux, use statfs to get available bytes
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err != nil {
		return -1
	}
	return int64(stat.Bavail) * int64(stat.Bsize)
}
