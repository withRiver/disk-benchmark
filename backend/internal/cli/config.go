package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// CLIConfig represents the CLI configuration.
type CLIConfig struct {
	Defaults TestDefaults  `yaml:"defaults" json:"defaults"`
	Output   OutputConfig  `yaml:"output" json:"output"`
	Logging  LoggingConfig `yaml:"logging" json:"logging"`
}

// TestDefaults contains default test parameters.
type TestDefaults struct {
	DiskPath   string   `yaml:"disk_path" json:"disk_path"`
	FileSize   string   `yaml:"file_size" json:"file_size"`
	Iterations int      `yaml:"iterations" json:"iterations"`
	BlockSizes []string `yaml:"block_sizes" json:"block_sizes"`
	QueueDepth int      `yaml:"queue_depth" json:"queue_depth"`
}

// OutputConfig contains output settings.
type OutputConfig struct {
	Format string `yaml:"format" json:"format"`
	Color  string `yaml:"color" json:"color"`
}

// LoggingConfig contains logging settings.
type LoggingConfig struct {
	Enabled bool   `yaml:"enabled" json:"enabled"`
	Path    string `yaml:"path" json:"path"`
	Level   string `yaml:"level" json:"level"`
}

// DefaultCLIConfig returns the default configuration.
func DefaultCLIConfig() *CLIConfig {
	return &CLIConfig{
		Defaults: TestDefaults{
			DiskPath:   "/tmp",
			FileSize:   "4GB",
			Iterations: 3,
			BlockSizes: []string{"4KB", "64KB", "1MB"},
			QueueDepth: 1,
		},
		Output: OutputConfig{
			Format: "table",
			Color:  "auto",
		},
		Logging: LoggingConfig{
			Enabled: false,
			Path:    "~/.disk-benchmark/logs/",
			Level:   "info",
		},
	}
}

// ConfigPath returns the default configuration file path.
func ConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".disk-benchmark/config.yaml"
	}
	return filepath.Join(home, ".disk-benchmark", "config.yaml")
}

// LoadConfig loads configuration from file.
func LoadConfig(path string) (*CLIConfig, error) {
	if path == "" {
		path = ConfigPath()
	}

	// Expand ~ to home directory
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(home, path[1:])
	}

	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return DefaultCLIConfig(), nil
	}

	// Setup viper
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType(filepath.Ext(path)[1:]) // yaml or json

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	config := &CLIConfig{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Apply environment variable overrides
	applyEnvOverrides(config)

	return config, nil
}

// SaveConfig saves configuration to file.
func SaveConfig(config *CLIConfig, path string) error {
	if path == "" {
		path = ConfigPath()
	}

	// Expand ~ to home directory
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(home, path[1:])
	}

	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Marshal to YAML
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	// Write file
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// applyEnvOverrides applies environment variable overrides.
func applyEnvOverrides(config *CLIConfig) {
	if v := os.Getenv("DISK_BENCHMARK_CONFIG"); v != "" {
		// Config path is handled elsewhere
	}

	if os.Getenv("DISK_BENCHMARK_NO_COLOR") != "" {
		config.Output.Color = "never"
	}

	if v := os.Getenv("DISK_BENCHMARK_LOG_LEVEL"); v != "" {
		config.Logging.Level = v
	}
}

// ValidateConfig validates the configuration.
func ValidateConfig(config *CLIConfig) error {
	// Validate output format
	format := strings.ToLower(config.Output.Format)
	if format != "table" && format != "json" && format != "csv" {
		return fmt.Errorf("invalid output format: %s (valid: table, json, csv)", config.Output.Format)
	}

	// Validate color setting
	color := strings.ToLower(config.Output.Color)
	if color != "auto" && color != "always" && color != "never" {
		return fmt.Errorf("invalid color setting: %s (valid: auto, always, never)", config.Output.Color)
	}

	// Validate log level
	level := strings.ToLower(config.Logging.Level)
	if level != "debug" && level != "info" && level != "warn" && level != "error" {
		return fmt.Errorf("invalid log level: %s (valid: debug, info, warn, error)", config.Logging.Level)
	}

	// Validate iterations
	if config.Defaults.Iterations < 1 {
		return fmt.Errorf("iterations must be at least 1")
	}

	return nil
}

// initConfig initializes a new configuration file.
func initConfig(force bool) error {
	path := ConfigPath()

	// Check if exists
	if _, err := os.Stat(path); err == nil && !force {
		return fmt.Errorf("config file already exists: %s (use --force to overwrite)", path)
	}

	config := DefaultCLIConfig()
	if err := SaveConfig(config, path); err != nil {
		return err
	}

	fmt.Printf("Configuration file created: %s\n", path)
	return nil
}

// showConfig displays the current configuration.
func showConfig() error {
	config, err := LoadConfig(cfgFile)
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(config)
	if err != nil {
		return err
	}

	fmt.Println("Current configuration:")
	fmt.Println(string(data))
	return nil
}

// setConfigValue sets a configuration value.
func setConfigValue(key, value string) error {
	config, err := LoadConfig(cfgFile)
	if err != nil {
		return err
	}

	// Parse key path
	parts := strings.Split(key, ".")
	if len(parts) != 2 {
		return fmt.Errorf("invalid key format: %s (expected: section.key)", key)
	}

	section, field := parts[0], parts[1]

	switch section {
	case "defaults":
		switch field {
		case "disk_path":
			config.Defaults.DiskPath = value
		case "file_size":
			config.Defaults.FileSize = value
		case "iterations":
			var iterations int
			if _, err := fmt.Sscanf(value, "%d", &iterations); err != nil {
				return fmt.Errorf("invalid iterations value: %s", value)
			}
			config.Defaults.Iterations = iterations
		case "queue_depth":
			var qd int
			if _, err := fmt.Sscanf(value, "%d", &qd); err != nil {
				return fmt.Errorf("invalid queue_depth value: %s", value)
			}
			config.Defaults.QueueDepth = qd
		default:
			return fmt.Errorf("unknown field: defaults.%s", field)
		}
	case "output":
		switch field {
		case "format":
			config.Output.Format = value
		case "color":
			config.Output.Color = value
		default:
			return fmt.Errorf("unknown field: output.%s", field)
		}
	case "logging":
		switch field {
		case "enabled":
			config.Logging.Enabled = value == "true"
		case "path":
			config.Logging.Path = value
		case "level":
			config.Logging.Level = value
		default:
			return fmt.Errorf("unknown field: logging.%s", field)
		}
	default:
		return fmt.Errorf("unknown section: %s", section)
	}

	// Validate
	if err := ValidateConfig(config); err != nil {
		return err
	}

	// Save
	if err := SaveConfig(config, cfgFile); err != nil {
		return err
	}

	fmt.Printf("Set %s = %s\n", key, value)
	return nil
}
