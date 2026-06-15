package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const perfDataSuffix = ".perf.data"

// Snapshot represents a single perf sampling snapshot.
type Snapshot struct {
	Timestamp time.Time
	Path      string
	Size      int64
}

// Store manages the on-disk ring buffer of perf sampling data.
type Store struct {
	baseDir string

	mu       sync.RWMutex
	index    []Snapshot // sorted by timestamp ascending
	maxDisk  int64      // in bytes
	retention time.Duration
}

// New creates a new Store with the given base directory and limits.
func New(baseDir string, maxDiskMB int64, retentionDays int) (*Store, error) {
	s := &Store{
		baseDir:   baseDir,
		maxDisk:   maxDiskMB * 1024 * 1024,
		retention: time.Duration(retentionDays) * 24 * time.Hour,
	}
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}
	if err := s.rebuildIndex(); err != nil {
		return nil, fmt.Errorf("failed to rebuild index: %w", err)
	}
	return s, nil
}

// rebuildIndex scans the data directory and rebuilds the in-memory index.
func (s *Store) rebuildIndex() error {
	s.index = nil

	err := filepath.Walk(s.baseDir, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if fi.IsDir() || !strings.HasSuffix(path, perfDataSuffix) {
			return nil
		}

		// Parse timestamp from directory structure: baseDir/YYYY-MM-DD/HHMMSS.mmm.perf.data
		rel, _ := filepath.Rel(s.baseDir, path)
		parts := strings.SplitN(rel, string(filepath.Separator), 2)
		if len(parts) < 2 {
			return nil
		}
		datePart := parts[0]
		filePart := strings.TrimSuffix(parts[1], perfDataSuffix)

		ts, err := time.Parse("2006-01-02/150405.000", datePart+"/"+filePart)
		if err != nil {
			// Try without milliseconds
			ts, err = time.Parse("2006-01-02/150405", datePart+"/"+filePart)
			if err != nil {
				return nil // Skip unparseable filenames
			}
		}

		s.index = append(s.index, Snapshot{
			Timestamp: ts,
			Path:      path,
			Size:      fi.Size(),
		})
		return nil
	})

	if err != nil {
		return err
	}

	sort.Slice(s.index, func(i, j int) bool {
		return s.index[i].Timestamp.Before(s.index[j].Timestamp)
	})
	return nil
}

// AddSnapshot adds a new snapshot to the index.
func (s *Store) AddSnapshot(path string, ts time.Time, size int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.index = append(s.index, Snapshot{
		Timestamp: ts, Path: path, Size: size,
	})
}

// EnforceLimits applies retention and capacity policies.
// Returns the number of files evicted.
func (s *Store) EnforceLimits() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	evicted := 0
	now := time.Now()

	// 1. Time-based eviction
	if s.retention > 0 {
		cutoff := now.Add(-s.retention)
		var kept []Snapshot
		for _, snap := range s.index {
			if snap.Timestamp.Before(cutoff) {
				os.Remove(snap.Path)
				evicted++
			} else {
				kept = append(kept, snap)
			}
		}
		s.index = kept
	}

	// 2. Capacity-based eviction (LRU: evict oldest days until under 80%)
	target := int64(float64(s.maxDisk) * 0.8)
	for {
		var total int64
		for _, snap := range s.index {
			total += snap.Size
		}
		if total <= target {
			break
		}
		if len(s.index) == 0 {
			break
		}

		// Evict the oldest day
		oldestDay := s.index[0].Timestamp.Format("2006-01-02")
		var kept []Snapshot
		for _, snap := range s.index {
			if snap.Timestamp.Format("2006-01-02") == oldestDay {
				os.Remove(snap.Path)
				evicted++
			} else {
				kept = append(kept, snap)
			}
		}
		s.index = kept
	}

	return evicted, nil
}

// EmergencyEviction performs an aggressive eviction to free immediate space.
func (s *Store) EmergencyEviction() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var freed int64
	// Remove oldest 10% of files
	removeCount := len(s.index) / 10
	if removeCount < 1 {
		removeCount = len(s.index)
	}

	for i := 0; i < removeCount && i < len(s.index); i++ {
		size := s.index[i].Size
		if err := os.Remove(s.index[i].Path); err == nil {
			freed += size
		}
	}
	s.index = s.index[removeCount:]
	return freed, nil
}

// FindByTime returns the snapshot closest to the given time.
func (s *Store) FindByTime(ts time.Time) *Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.index) == 0 {
		return nil
	}

	// Binary search for closest
	idx := sort.Search(len(s.index), func(i int) bool {
		return !s.index[i].Timestamp.Before(ts)
	})

	if idx == 0 {
		return &s.index[0]
	}
	if idx >= len(s.index) {
		return &s.index[len(s.index)-1]
	}

	// Return the closest
	before := s.index[idx-1]
	after := s.index[idx]
	if ts.Sub(before.Timestamp) < after.Timestamp.Sub(ts) {
		return &before
	}
	return &after
}

// FindByRange returns all snapshots within the given time range.
func (s *Store) FindByRange(from, to time.Time) []Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Snapshot
	for _, snap := range s.index {
		if (snap.Timestamp.Equal(from) || snap.Timestamp.After(from)) &&
			(snap.Timestamp.Equal(to) || snap.Timestamp.Before(to)) {
			result = append(result, snap)
		}
	}
	return result
}

// Latest returns the N most recent snapshots.
func (s *Store) Latest(n int) []Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if n > len(s.index) {
		n = len(s.index)
	}
	result := make([]Snapshot, n)
	copy(result, s.index[len(s.index)-n:])
	return result
}

// Stats returns storage statistics.
func (s *Store) Stats() (totalSize int64, fileCount int) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, snap := range s.index {
		totalSize += snap.Size
	}
	return totalSize, len(s.index)
}

// AvailableRange returns the earliest and latest snapshot timestamps.
func (s *Store) AvailableRange() (time.Time, time.Time, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.index) == 0 {
		return time.Time{}, time.Time{}, false
	}
	return s.index[0].Timestamp, s.index[len(s.index)-1].Timestamp, true
}
