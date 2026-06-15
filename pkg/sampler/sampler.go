package sampler

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yunzhimianshi/c4p/pkg/log"
)

// Sampler manages the continuous perf sampling loop.
type Sampler struct {
	runner   *PerfRunner
	interval time.Duration
	logger   *log.Logger

	mu          sync.RWMutex
	running     atomic.Bool
	cancel      context.CancelFunc
	cycleCount  atomic.Int64
	lastResult  *Result

	// Metrics callback
	onCycle func(*Result)
}

// New creates a new Sampler.
func New(runner *PerfRunner, interval time.Duration, logger *log.Logger) *Sampler {
	return &Sampler{
		runner:   runner,
		interval: interval,
		logger:   logger,
	}
}

// OnCycle registers a callback for each completed cycle.
func (s *Sampler) OnCycle(fn func(*Result)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onCycle = fn
}

// Start begins the sampling loop in a goroutine.
func (s *Sampler) Start() {
	if !s.running.CompareAndSwap(false, true) {
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	go func() {
		s.logger.Info("sampler started", "freq", "99Hz", "interval", s.interval.String())
		defer s.running.Store(false)

		for {
			select {
			case <-ctx.Done():
				s.logger.Info("sampler stopped")
				return
			default:
			}

			cycleNum := s.cycleCount.Add(1)
			result := s.runner.RunOnce(ctx, cycleNum)

			s.mu.Lock()
			s.lastResult = result
			cb := s.onCycle
			s.mu.Unlock()

			if cb != nil {
				cb(result)
			}

			if !result.Success {
				s.logger.Warn("sampling cycle failed",
					"cycle", cycleNum,
					"error", result.Error,
					"duration", result.Duration.String(),
				)
				// Backoff on failure: wait 2x interval before retry
				select {
				case <-ctx.Done():
					return
				case <-time.After(s.interval * 2):
				}
			} else {
				s.logger.Debug("sampling cycle complete",
					"cycle", cycleNum,
					"file", result.OutputFile,
					"duration", result.Duration.String(),
				)
				// Wait for the configured interval
				select {
				case <-ctx.Done():
					return
				case <-time.After(s.interval):
				}
			}
		}
	}()
}

// Stop gracefully stops the sampling loop.
func (s *Sampler) Stop() {
	if s.running.Load() {
		s.cancel()
	}
}

// IsRunning returns whether the sampler is actively running.
func (s *Sampler) IsRunning() bool {
	return s.running.Load()
}

// CycleCount returns the total number of completed sampling cycles.
func (s *Sampler) CycleCount() int64 {
	return s.cycleCount.Load()
}
