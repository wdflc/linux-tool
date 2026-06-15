package export

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/yunzhimianshi/c4p/pkg/storage"
)

// Metadata contains metadata about an exported snapshot.
type Metadata struct {
	Timestamp    string `json:"timestamp"`
	Hostname     string `json:"hostname"`
	Duration     string `json:"sampling_duration"`
	Freq         int    `json:"perf_frequency"`
	Kernel       string `json:"kernel_version"`
	OriginalPath string `json:"original_path"`
}

// ExportSnapshot exports a single snapshot to the given output path.
func ExportSnapshot(snap storage.Snapshot, outputPath string, withMeta bool, freq int) error {
	// Copy file
	src, err := os.Open(snap.Path)
	if err != nil {
		return fmt.Errorf("failed to open source: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy: %w", err)
	}

	// Write metadata sidecar
	if withMeta {
		metaPath := outputPath + ".meta.json"
		hostname, _ := os.Hostname()
		kernel, _ := os.ReadFile("/proc/sys/kernel/osrelease")
		kernelStr := string(kernel)
		if len(kernelStr) > 64 {
			kernelStr = kernelStr[:64]
		}

		meta := Metadata{
			Timestamp:    snap.Timestamp.UTC().Format(time.RFC3339),
			Hostname:     hostname,
			Duration:     "10s",
			Freq:         freq,
			Kernel:       kernelStr,
			OriginalPath: snap.Path,
		}

		metaData, _ := json.MarshalIndent(meta, "", "  ")
		os.WriteFile(metaPath, metaData, 0644)
	}

	return nil
}

// ExportRange exports all snapshots in a time range to a directory.
func ExportRange(snaps []storage.Snapshot, outputDir string, withMeta bool, freq int) ([]string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	var exported []string
	for _, snap := range snaps {
		filename := snap.Timestamp.UTC().Format("150405.000") + ".perf.data"
		outPath := filepath.Join(outputDir, filename)
		if err := ExportSnapshot(snap, outPath, withMeta, freq); err != nil {
			return exported, fmt.Errorf("failed to export %s: %w", snap.Path, err)
		}
		exported = append(exported, outPath)
	}
	return exported, nil
}

// FormatList formats a list of snapshots as a table string.
func FormatList(snaps []storage.Snapshot) string {
	if len(snaps) == 0 {
		return "No snapshots found."
	}

	header := fmt.Sprintf("%-25s %-12s %-8s\n", "TIMESTAMP", "SIZE", "FILE")
	sep := fmt.Sprintf("%-25s %-12s %-8s\n", "---", "---", "---")
	var body string
	for _, snap := range snaps {
		sizeStr := formatSize(snap.Size)
		ts := snap.Timestamp.UTC().Format("2006-01-02 15:04:05")
		body += fmt.Sprintf("%-25s %-12s %-8s\n", ts, sizeStr, filepath.Base(snap.Path))
	}
	return header + sep + body
}

func formatSize(bytes int64) string {
	switch {
	case bytes >= 1024*1024:
		return fmt.Sprintf("%.1fMB", float64(bytes)/(1024*1024))
	case bytes >= 1024:
		return fmt.Sprintf("%.1fKB", float64(bytes)/1024)
	default:
		return fmt.Sprintf("%dB", bytes)
	}
}
