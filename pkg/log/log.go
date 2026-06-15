// Package log provides structured JSON logging for the c4p daemon.
package log

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Level represents a log severity level.
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "debug"
	case INFO:
		return "info"
	case WARN:
		return "warn"
	case ERROR:
		return "error"
	case FATAL:
		return "fatal"
	default:
		return "unknown"
	}
}

// Logger is a structured JSON logger.
type Logger struct {
	mu       sync.Mutex
	out      io.Writer
	level    Level
	fields   map[string]interface{}
}

// New creates a new Logger with the given level.
func New(level Level) *Logger {
	return &Logger{
		out:    os.Stderr,
		level:  level,
		fields: make(map[string]interface{}),
	}
}

// With returns a new Logger with the given key-value fields added.
func (l *Logger) With(kv ...interface{}) *Logger {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := &Logger{out: l.out, level: l.level, fields: make(map[string]interface{})}
	for k, v := range l.fields {
		n.fields[k] = v
	}
	for i := 0; i < len(kv)-1; i += 2 {
		if key, ok := kv[i].(string); ok {
			n.fields[key] = kv[i+1]
		}
	}
	return n
}

func (l *Logger) log(level Level, msg string, extra map[string]interface{}) {
	if level < l.level {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	entry := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339Nano),
		"level":     level.String(),
		"msg":       msg,
	}
	for k, v := range l.fields {
		entry[k] = v
	}
	for k, v := range extra {
		entry[k] = v
	}

	data, err := json.Marshal(entry)
	if err != nil {
		fmt.Fprintf(l.out, `{"level":"error","msg":"json marshal failed","error":"%s"}`, err)
		return
	}
	fmt.Fprintln(l.out, string(data))

	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs at debug level.
func (l *Logger) Debug(msg string, kv ...interface{}) {
	l.log(DEBUG, msg, toMap(kv))
}

// Info logs at info level.
func (l *Logger) Info(msg string, kv ...interface{}) {
	l.log(INFO, msg, toMap(kv))
}

// Warn logs at warn level.
func (l *Logger) Warn(msg string, kv ...interface{}) {
	l.log(WARN, msg, toMap(kv))
}

// Error logs at error level.
func (l *Logger) Error(msg string, kv ...interface{}) {
	l.log(ERROR, msg, toMap(kv))
}

// Fatal logs at fatal level and exits with code 1.
func (l *Logger) Fatal(msg string, kv ...interface{}) {
	l.log(FATAL, msg, toMap(kv))
}

func toMap(kv []interface{}) map[string]interface{} {
	m := make(map[string]interface{})
	for i := 0; i < len(kv)-1; i += 2 {
		if key, ok := kv[i].(string); ok {
			m[key] = kv[i+1]
		}
	}
	return m
}

// ParseLevel parses a string into a Level. Returns INFO if unknown.
func ParseLevel(s string) Level {
	switch s {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}
}
