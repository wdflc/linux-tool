package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the c4p daemon.
type Config struct {
	// DataDir is the directory for storing perf sampling data.
	DataDir string `mapstructure:"data-dir"`

	// ListenAddr is the HTTP server listen address.
	ListenAddr string `mapstructure:"listen"`

	// Sampling frequency in Hz (samples per second).
	Freq int `mapstructure:"freq"`

	// CycleDuration is the duration of each sampling cycle.
	CycleDuration time.Duration `mapstructure:"cycle"`

	// MaxDiskMB is the maximum disk usage in MB before eviction.
	MaxDiskMB int64 `mapstructure:"max-disk"`

	// RetentionDays is the maximum age of data in days.
	RetentionDays int `mapstructure:"retention"`

	// CPUs restricts sampling to specific CPUs (e.g., "0-3,7").
	CPUs string `mapstructure:"cpus"`

	// FlameGraphDir is the directory containing FlameGraph scripts.
	FlameGraphDir string `mapstructure:"flamegraph-dir"`

	// LogLevel is the log level (debug, info, warn, error).
	LogLevel string `mapstructure:"log-level"`

	// LogDir is the directory for log files.
	LogDir string `mapstructure:"log-dir"`

	// LogMaxFiles is the maximum number of rotated log files to keep.
	LogMaxFiles int `mapstructure:"log-max-files"`

	// CallGraphMode is the perf call graph mode (fp, dwarf, lbr).
	CallGraphMode string `mapstructure:"call-graph"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		DataDir:       "/var/lib/c4p",
		ListenAddr:    "127.0.0.1:9877",
		Freq:          99,
		CycleDuration: 10 * time.Second,
		MaxDiskMB:     5120,
		RetentionDays: 7,
		CPUs:          "",
		FlameGraphDir: "",
		LogLevel:      "info",
		LogDir:        "/var/log/c4p",
		LogMaxFiles:   7,
		CallGraphMode: "fp",
	}
}

// LoadConfig reads configuration from viper.
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := DefaultConfig()
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// PerfArgs returns the perf record command-line arguments based on the config.
func (c *Config) PerfArgs() []string {
	args := []string{
		"record",
		"-F", itoa(c.Freq),
		"-a",
		"-g",
	}

	if c.CallGraphMode == "dwarf" {
		args = append(args, "--call-graph", "dwarf")
	} else {
		args = append(args, "--call-graph", "fp")
	}

	if c.CPUs != "" {
		args = append(args, "--cpu", c.CPUs)
	}

	args = append(args, "--sleep", itoa(int(c.CycleDuration.Seconds())))
	return args
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// ParseCPUs parses a CPU list string like "0-3,7" into a slice of CPU indices.
func ParseCPUs(cpus string) ([]int, error) {
	cpus = strings.TrimSpace(cpus)
	if cpus == "" {
		return nil, nil
	}

	var result []int
	ranges := strings.Split(cpus, ",")
	for _, r := range ranges {
		r = strings.TrimSpace(r)
		bounds := strings.SplitN(r, "-", 2)
		if len(bounds) == 1 {
			id := atoi(bounds[0])
			result = append(result, id)
		} else {
			start := atoi(bounds[0])
			end := atoi(bounds[1])
			for i := start; i <= end; i++ {
				result = append(result, i)
			}
		}
	}
	return result, nil
}

func atoi(s string) int {
	s = strings.TrimSpace(s)
	n := 0
	for _, c := range []byte(s) {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
