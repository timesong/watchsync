// Package config handles loading configuration from CLI flags or a YAML file.
package config

import (
	"flag"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds all runtime configuration.
type Config struct {
	// Source directory to watch.
	Src string `yaml:"src"`
	// Destination directory to sync into.
	Dst string `yaml:"dst"`
	// FullSync performs an initial full sync on startup when true.
	FullSync bool `yaml:"full_sync"`
	// DebounceMs is the debounce delay in milliseconds for file events.
	DebounceMs int `yaml:"debounce_ms"`
	// Ignores is a list of glob patterns to exclude from sync.
	Ignores []string `yaml:"ignores"`
}

// Load parses CLI flags first; if --config is provided the YAML file
// is loaded and then any explicitly-set flags override it.
func Load() (*Config, error) {
	cfg := &Config{
		FullSync:   true,
		DebounceMs: 200,
	}

	var configFile string
	flag.StringVar(&configFile, "config", "", "path to YAML config file")
	flag.StringVar(&cfg.Src, "src", "", "source directory to watch (required)")
	flag.StringVar(&cfg.Dst, "dst", "", "destination directory to sync into (required)")
	flag.BoolVar(&cfg.FullSync, "full-sync", true, "perform full sync on startup")
	flag.IntVar(&cfg.DebounceMs, "debounce", 200, "debounce delay in milliseconds")
	flag.Parse()

	// If a config file is given, load it first (flags take precedence).
	if configFile != "" {
		if err := loadYAML(configFile, cfg); err != nil {
			return nil, fmt.Errorf("config: load YAML %q: %w", configFile, err)
		}
		// Re-parse so explicit flags override YAML values.
		flag.Parse()
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func loadYAML(path string, cfg *Config) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return yaml.NewDecoder(f).Decode(cfg)
}

func (c *Config) validate() error {
	if c.Src == "" {
		return fmt.Errorf("config: --src is required")
	}
	if c.Dst == "" {
		return fmt.Errorf("config: --dst is required")
	}
	if info, err := os.Stat(c.Src); err != nil || !info.IsDir() {
		return fmt.Errorf("config: src %q does not exist or is not a directory", c.Src)
	}
	return nil
}
