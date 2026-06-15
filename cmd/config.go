package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// viperFromFlags creates a viper instance initialized from the config file,
// environment variables, and defaults.
func viperFromFlags() *viper.Viper {
	v := viper.New()
	v.SetConfigName("c4p")
	v.SetConfigType("yaml")

	// Config file search paths
	v.AddConfigPath("/etc/c4p")
	v.AddConfigPath(".")

	// Environment variable overrides (C4P_DATA_DIR, C4P_LISTEN, etc.)
	v.SetEnvPrefix("C4P")
	v.AutomaticEnv()

	// Apply defaults (matches config.DefaultConfig)
	v.SetDefault("data-dir", "/var/lib/c4p")
	v.SetDefault("listen", "127.0.0.1:9877")
	v.SetDefault("freq", 99)
	v.SetDefault("cycle", "10s")
	v.SetDefault("max-disk", 5120)
	v.SetDefault("retention", 7)
	v.SetDefault("cpus", "")
	v.SetDefault("flamegraph-dir", "")
	v.SetDefault("log-level", "info")
	v.SetDefault("log-dir", "/var/log/c4p")
	v.SetDefault("log-max-files", 7)
	v.SetDefault("call-graph", "fp")

	// Try to read config file
	if cfgFile != "" {
		v.SetConfigFile(cfgFile)
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			// Config found but failed to parse
			fmt.Fprintf(os.Stderr, "Warning: failed to parse config: %v\n", err)
		}
	}

	return v
}
