package config

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	TCP          TCPConfig          `yaml:"tcp"`
	Notification NotificationConfig `yaml:"notification"`
}

type TCPConfig struct {
	ServerEnabled bool `yaml:"server_enabled"`
	Port          int  `yaml:"port"`
}

type NotificationConfig struct {
	TimeoutSeconds         int      `yaml:"timeout_seconds"`
	ListSizeDuplicates     int      `yaml:"list_size_duplicates"`
	IgnoreTitles           []string `yaml:"ignore_titles"`
	KeywordsToIgnore       []string `yaml:"keywords_to_ignore"`
	RegexesToIgnoreTitle   []string `yaml:"regexes_to_ignore_title"`
	RegexesToIgnoreContent []string `yaml:"regexes_to_ignore_content"`
}

func Load() (*Config, error) {
	// Determine config directory
	configDir := getConfigDir()
	configFile := filepath.Join(configDir, "config")

	// Check if config file exists, if not create default
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return createDefaultConfig(configDir, configFile)
	}

	// Load existing config
	data, err := os.ReadFile(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate config
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func getConfigDir() string {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(configHome, "an2linux")
}

func createDefaultConfig(configDir, configFile string) (*Config, error) {
	// Create config directory
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create default config
	cfg := &Config{
		TCP: TCPConfig{
			ServerEnabled: true,
			Port:          46352,
		},
		Notification: NotificationConfig{
			TimeoutSeconds:         5,
			ListSizeDuplicates:     0,
			IgnoreTitles:           []string{"AN2Linux", "title"},
			KeywordsToIgnore:       []string{},
			RegexesToIgnoreTitle:   []string{},
			RegexesToIgnoreContent: []string{},
		},
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal default config: %w", err)
	}

	if err := os.WriteFile(configFile, data, 0644); err != nil {
		return nil, fmt.Errorf("failed to write default config: %w", err)
	}

	logConfigCreated(configFile)
	return cfg, nil
}

func validateConfig(cfg *Config) error {
	// Validate TCP port
	if cfg.TCP.Port < 0 || cfg.TCP.Port > 65535 {
		return fmt.Errorf("invalid TCP port: %d", cfg.TCP.Port)
	}

	// Validate notification settings
	if cfg.Notification.TimeoutSeconds < 0 {
		return fmt.Errorf("invalid notification timeout: %d", cfg.Notification.TimeoutSeconds)
	}

	if cfg.Notification.ListSizeDuplicates < 0 || cfg.Notification.ListSizeDuplicates > 50 {
		return fmt.Errorf("invalid list size for duplicates: %d", cfg.Notification.ListSizeDuplicates)
	}

	return nil
}

func logConfigCreated(configFile string) {
	slog.Info("Created new default configuration file", "path", configFile)
	slog.Info("Exiting... (why?) so you can look at and edit the configuration file, after that run this program again")
	fmt.Printf("Created new default configuration file at \"%s\"\n", configFile)
	fmt.Println("Exiting... (why?) so you can look at and edit the configuration file, after that run this program again")
}
