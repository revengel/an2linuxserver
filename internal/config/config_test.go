package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := t.TempDir()

	// Set XDG_CONFIG_HOME to our temp directory
	oldXDG := os.Getenv("XDG_CONFIG_HOME")
	defer os.Setenv("XDG_CONFIG_HOME", oldXDG)
	os.Setenv("XDG_CONFIG_HOME", tempDir)

	configDir := filepath.Join(tempDir, "an2linux")
	configFile := filepath.Join(configDir, "config")

	t.Run("Create default config when none exists", func(t *testing.T) {
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		// Check default values
		if !cfg.TCP.ServerEnabled {
			t.Error("Expected TCP server to be enabled by default")
		}
		if cfg.TCP.Port != 46352 {
			t.Errorf("Expected default port 46352, got %d", cfg.TCP.Port)
		}
		if cfg.Notification.TimeoutSeconds != 5 {
			t.Errorf("Expected default timeout 5, got %d", cfg.Notification.TimeoutSeconds)
		}
	})

	t.Run("Load existing config", func(t *testing.T) {
		// Create a config file with custom values
		configContent := `tcp:
  server_enabled: false
  port: 8080
notification:
  timeout_seconds: 10
  list_size_duplicates: 5
  ignore_titles:
    - "test1"
    - "test2"
  keywords_to_ignore:
    - "spam"
    - "ads"
  regexes_to_ignore_title:
    - ".*notification.*"
  regexes_to_ignore_content:
    - ".*promo.*"
`

		err := os.MkdirAll(configDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create config directory: %v", err)
		}

		err = os.WriteFile(configFile, []byte(configContent), 0644)
		if err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		if cfg.TCP.ServerEnabled {
			t.Error("Expected TCP server to be disabled")
		}
		if cfg.TCP.Port != 8080 {
			t.Errorf("Expected port 8080, got %d", cfg.TCP.Port)
		}
		if cfg.Notification.TimeoutSeconds != 10 {
			t.Errorf("Expected timeout 10, got %d", cfg.Notification.TimeoutSeconds)
		}
		if cfg.Notification.ListSizeDuplicates != 5 {
			t.Errorf("Expected list size 5, got %d", cfg.Notification.ListSizeDuplicates)
		}
		if len(cfg.Notification.IgnoreTitles) != 2 {
			t.Errorf("Expected 2 ignore titles, got %d", len(cfg.Notification.IgnoreTitles))
		}
		if len(cfg.Notification.KeywordsToIgnore) != 2 {
			t.Errorf("Expected 2 keywords to ignore, got %d", len(cfg.Notification.KeywordsToIgnore))
		}
	})

	t.Run("Invalid port number", func(t *testing.T) {
		configContent := `tcp:
  server_enabled: true
  port: 99999
notification:
  timeout_seconds: 5`

		err := os.WriteFile(configFile, []byte(configContent), 0644)
		if err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		_, err = Load()
		if err == nil {
			t.Error("Expected validation error for invalid port")
		}
	})

	t.Run("Invalid timeout seconds", func(t *testing.T) {
		configContent := `tcp:
  server_enabled: true
  port: 8080
notification:
  timeout_seconds: -1`

		err := os.WriteFile(configFile, []byte(configContent), 0644)
		if err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		_, err = Load()
		if err == nil {
			t.Error("Expected validation error for invalid timeout")
		}
	})

	t.Run("Invalid list size duplicates", func(t *testing.T) {
		configContent := `tcp:
  server_enabled: true
  port: 8080
notification:
  timeout_seconds: 5
  list_size_duplicates: 100`

		err := os.WriteFile(configFile, []byte(configContent), 0644)
		if err != nil {
			t.Fatalf("Failed to write config file: %v", err)
		}

		_, err = Load()
		if err == nil {
			t.Error("Expected validation error for invalid list size")
		}
	})
}

func TestValidateConfig(t *testing.T) {
	t.Run("Valid config", func(t *testing.T) {
		cfg := &Config{
			TCP: TCPConfig{
				ServerEnabled: true,
				Port:          8080,
			},
			Notification: NotificationConfig{
				TimeoutSeconds:     5,
				ListSizeDuplicates: 10,
			},
		}

		err := validateConfig(cfg)
		if err != nil {
			t.Errorf("Expected no validation error, got: %v", err)
		}
	})

	t.Run("Invalid port - too low", func(t *testing.T) {
		cfg := &Config{
			TCP: TCPConfig{
				ServerEnabled: true,
				Port:          -1,
			},
		}

		err := validateConfig(cfg)
		if err == nil {
			t.Error("Expected validation error for port too low")
		}
	})

	t.Run("Invalid port - too high", func(t *testing.T) {
		cfg := &Config{
			TCP: TCPConfig{
				ServerEnabled: true,
				Port:          65536,
			},
		}

		err := validateConfig(cfg)
		if err == nil {
			t.Error("Expected validation error for port too high")
		}
	})

	t.Run("Invalid timeout", func(t *testing.T) {
		cfg := &Config{
			TCP: TCPConfig{
				ServerEnabled: true,
				Port:          8080,
			},
			Notification: NotificationConfig{
				TimeoutSeconds: -1,
			},
		}

		err := validateConfig(cfg)
		if err == nil {
			t.Error("Expected validation error for negative timeout")
		}
	})

	t.Run("Invalid list size", func(t *testing.T) {
		cfg := &Config{
			TCP: TCPConfig{
				ServerEnabled: true,
				Port:          8080,
			},
			Notification: NotificationConfig{
				TimeoutSeconds:     5,
				ListSizeDuplicates: -1,
			},
		}

		err := validateConfig(cfg)
		if err == nil {
			t.Error("Expected validation error for negative list size")
		}
	})

	t.Run("Invalid list size - too large", func(t *testing.T) {
		cfg := &Config{
			TCP: TCPConfig{
				ServerEnabled: true,
				Port:          8080,
			},
			Notification: NotificationConfig{
				TimeoutSeconds:     5,
				ListSizeDuplicates: 51,
			},
		}

		err := validateConfig(cfg)
		if err == nil {
			t.Error("Expected validation error for list size too large")
		}
	})
}
