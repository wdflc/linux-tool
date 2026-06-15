package breaker

import (
	"sync"
	"sync/atomic"
	"time"
)

// State represents the circuit breaker state.
type State int

const (
	StateClosed   State = iota // Normal operation
	StateDegraded              // Throttled or degraded
)

// CircuitBreaker monitors daemon health and manages degraded states.
type CircuitBreaker struct {
	mu sync.RWMutex

	state State

	// CPU monitoring
	cpuSamples    []float64
	cpuSampleIdx  int
	throttled     atomic.Bool
	throttleSince time.Time

	// Config
	cpuHighThreshold float64 // throttle when CPU > this for sustained period
	cpuLowThreshold  float64 // recover when CPU < this for sustained period
	highDuration     time.Duration
	recoveryDuration time.Duration
}

// New creates a new CircuitBreaker.
func New() *CircuitBreaker {
	return &CircuitBreaker{
		state:            StateClosed,
		cpuSamples:       make([]float64, 60), // 1 sample/sec, 60s window
		cpuHighThreshold: 5.0,
		cpuLowThreshold:  3.0,
		highDuration:     60 * time.Second,
		recoveryDuration: 300 * time.Second,
	}
}

// RecordCPUUsage records a CPU usage sample.
func (cb *CircuitBreaker) RecordCPUUsage(percent float64) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.cpuSamples[cb.cpuSampleIdx%len(cb.cpuSamples)] = percent
	cb.cpuSampleIdx++
}

// CheckCPUThrottle checks if CPU usage requires throttling or can recover.
// Returns true if throttled, false otherwise.
func (cb *CircuitBreaker) CheckCPUThrottle() bool {
	cb.mu.RLock()
	avg := cb.averageCPU()
	samples := cb.cpuSampleIdx
	cb.mu.RUnlock()

	if samples < 10 {
		return cb.throttled.Load() // Not enough data yet
	}

	if avg > cb.cpuHighThreshold {
		if !cb.throttled.Load() {
			cb.mu.Lock()
			if cb.cpuSampleIdx >= 10 {
				cb.throttled.Store(true)
				cb.throttleSince = time.Now()
			}
			cb.mu.Unlock()
		}
	} else if avg < cb.cpuLowThreshold && cb.throttled.Load() {
		if time.Since(cb.throttleSince) > cb.recoveryDuration {
			cb.throttled.Store(false)
		}
	}

	return cb.throttled.Load()
}

// IsThrottled returns whether the daemon is currently throttled.
func (cb *CircuitBreaker) IsThrottled() bool {
	return cb.throttled.Load()
}

// State returns the current breaker state.
func (cb *CircuitBreaker) State() State {
	if cb.throttled.Load() {
		return StateDegraded
	}
	return StateClosed
}

func (cb *CircuitBreaker) averageCPU() float64 {
	n := cb.cpuSampleIdx
	if n > len(cb.cpuSamples) {
		n = len(cb.cpuSamples)
	}
	if n == 0 {
		return 0
	}
	var sum float64
	for i := 0; i < n; i++ {
		sum += cb.cpuSamples[i]
	}
	return sum / float64(n)
}
