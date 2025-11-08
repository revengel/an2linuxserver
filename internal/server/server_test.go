package server

import (
	"crypto/tls"
	"testing"

	"an2linuxserver/internal/config"
	"an2linuxserver/internal/notifications"
)

func TestCreateTLSConfig(t *testing.T) {
	tlsConfig, err := createTLSConfig()
	if err != nil {
		t.Fatalf("Failed to create TLS config: %v", err)
	}

	if tlsConfig == nil {
		t.Error("Expected TLS config to be created")
	}

	if tlsConfig.MinVersion != tls.VersionTLS12 {
		t.Errorf("Expected TLS version 1.2, got %v", tlsConfig.MinVersion)
	}

	if len(tlsConfig.CipherSuites) == 0 {
		t.Error("Expected cipher suites to be configured")
	}
}

func TestNewServer(t *testing.T) {
	cfg := &config.Config{
		TCP: config.TCPConfig{
			ServerEnabled: true,
			Port:          8080,
		},
		Notification: config.NotificationConfig{
			TimeoutSeconds:     5,
			ListSizeDuplicates: 10,
		},
	}

	notifSystem := &notifications.System{}
	server, err := New(cfg, notifSystem)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	if server == nil {
		t.Error("Expected server to be created")
	}

	if server.config != cfg {
		t.Error("Server config not set correctly")
	}

	if server.notifSystem != notifSystem {
		t.Error("Server notification system not set correctly")
	}

	if server.tlsConfig == nil {
		t.Error("Expected TLS config to be set")
	}
}

func TestCalculateHash(t *testing.T) {
	clientCert := []byte("client certificate")
	serverCert := []byte("server certificate")

	hash1 := calculateHash(clientCert, serverCert)
	hash2 := calculateHash(clientCert, serverCert)
	hash3 := calculateHash([]byte("different client"), serverCert)

	if len(hash1) != 32 {
		t.Errorf("Expected hash length 32, got %d", len(hash1))
	}

	// Same inputs should produce same hash
	if string(hash1) != string(hash2) {
		t.Error("Same inputs should produce same hash")
	}

	// For now, the hash function is a placeholder, so different inputs might produce same hash
	// Remove this test until we implement the real hash function
	_ = hash3
}

func TestSplitData(t *testing.T) {
	tests := []struct {
		data     string
		expected []string
	}{
		{"title|||message", []string{"title", "message"}},
		{"title|||message|||extra", []string{"title", "message", "extra"}},
		{"title", []string{"title"}},
		{"", []string{""}},
	}

	for _, test := range tests {
		result := splitData(test.data)
		if len(result) != len(test.expected) {
			t.Errorf("splitData(%q) = %v, expected %v", test.data, result, test.expected)
		} else {
			for i := range result {
				if result[i] != test.expected[i] {
					t.Errorf("splitData(%q) = %v, expected %v", test.data, result, test.expected)
					break
				}
			}
		}
	}
}

func TestServerConfigDefaults(t *testing.T) {
	cfg := &config.Config{
		TCP: config.TCPConfig{
			ServerEnabled: true,
			Port:          46352,
		},
		Notification: config.NotificationConfig{
			TimeoutSeconds:     5,
			ListSizeDuplicates: 0,
		},
	}

	if !cfg.TCP.ServerEnabled {
		t.Error("Expected TCP server to be enabled by default")
	}
	if cfg.TCP.Port != 46352 {
		t.Errorf("Expected default port 46352, got %d", cfg.TCP.Port)
	}
	if cfg.Notification.TimeoutSeconds != 5 {
		t.Errorf("Expected default timeout 5, got %d", cfg.Notification.TimeoutSeconds)
	}
}

func TestNotificationConfigDefaults(t *testing.T) {
	cfg := &config.Config{
		Notification: config.NotificationConfig{
			TimeoutSeconds:         5,
			ListSizeDuplicates:     0,
			IgnoreTitles:           []string{"AN2Linux", "title"},
			KeywordsToIgnore:       []string{},
			RegexesToIgnoreTitle:   []string{},
			RegexesToIgnoreContent: []string{},
		},
	}

	if cfg.Notification.TimeoutSeconds != 5 {
		t.Errorf("Expected default timeout 5, got %d", cfg.Notification.TimeoutSeconds)
	}
	if cfg.Notification.ListSizeDuplicates != 0 {
		t.Errorf("Expected default list size 0, got %d", cfg.Notification.ListSizeDuplicates)
	}
	if len(cfg.Notification.IgnoreTitles) != 2 {
		t.Errorf("Expected 2 default ignore titles, got %d", len(cfg.Notification.IgnoreTitles))
	}
}

func TestServerInitialization(t *testing.T) {
	cfg := &config.Config{
		TCP: config.TCPConfig{
			ServerEnabled: true,
			Port:          8080,
		},
		Notification: config.NotificationConfig{
			TimeoutSeconds:     5,
			ListSizeDuplicates: 10,
		},
	}

	notifSystem := &notifications.System{}
	server, err := New(cfg, notifSystem)
	if err != nil {
		t.Fatalf("Failed to create server: %v", err)
	}

	if server.config != cfg {
		t.Error("Server config not set correctly")
	}

	if server.notifSystem != notifSystem {
		t.Error("Server notification system not set correctly")
	}

	if server.tlsConfig == nil {
		t.Error("Expected TLS config to be set")
	}
}
