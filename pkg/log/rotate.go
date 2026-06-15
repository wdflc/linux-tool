package log

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// RotateWriter writes logs to a file with daily rotation.
type RotateWriter struct {
	dir      string
	name     string
	file     *os.File
	curDate  string
	maxFiles int
}

// NewRotateWriter creates a new RotateWriter.
func NewRotateWriter(dir, name string, maxFiles int) *RotateWriter {
	return &RotateWriter{dir: dir, name: name, maxFiles: maxFiles}
}

// Write implements io.Writer.
func (w *RotateWriter) Write(p []byte) (int, error) {
	today := time.Now().UTC().Format("2006-01-02")
	if w.file == nil || today != w.curDate {
		w.rotate(today)
	}
	return w.file.Write(p)
}

func (w *RotateWriter) rotate(today string) {
	if w.file != nil {
		w.file.Close()
	}
	w.curDate = today
	logPath := filepath.Join(w.dir, fmt.Sprintf("%s-%s.log", w.name, today))
	os.MkdirAll(w.dir, 0755)
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		// Fall back to stderr
		fmt.Fprintf(os.Stderr, "failed to open log file %s: %v\n", logPath, err)
		w.file = os.Stderr
		return
	}
	w.file = f
	w.cleanOld()
}

func (w *RotateWriter) cleanOld() {
	if w.maxFiles <= 0 {
		return
	}
	entries, _ := os.ReadDir(w.dir)
	var logFiles []os.DirEntry
	for _, e := range entries {
		if !e.IsDir() && len(e.Name()) > len(w.name) && e.Name()[:len(w.name)] == w.name {
			logFiles = append(logFiles, e)
		}
	}
	if len(logFiles) > w.maxFiles {
		// Keep the newest maxFiles, remove the rest
		for i := 0; i < len(logFiles)-w.maxFiles; i++ {
			os.Remove(filepath.Join(w.dir, logFiles[i].Name()))
		}
	}
}
