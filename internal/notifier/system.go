package notifier

import (
	"crypto/sha256"
	"fmt"
	"log/slog"
	"regexp"
	"sync"

	"an2linuxserver/internal/notifications"

	"github.com/godbus/dbus/v5"
)

type System struct {
	config       NotificationConfig
	latestHashes map[string]struct{}
	mu           sync.RWMutex
	conn         *dbus.Conn
}

type NotificationConfig struct {
	TimeoutSeconds         int      `yaml:"timeout_seconds"`
	ListSizeDuplicates     int      `yaml:"list_size_duplicates"`
	IgnoreTitles           []string `yaml:"ignore_titles"`
	KeywordsToIgnore       []string `yaml:"keywords_to_ignore"`
	RegexesToIgnoreTitle   []string `yaml:"regexes_to_ignore_title"`
	RegexesToIgnoreContent []string `yaml:"regexes_to_ignore_content"`
}

func NewSystem(config NotificationConfig) (*System, error) {
	// Connect to D-Bus
	conn, err := dbus.SessionBus()
	if err != nil {
		slog.Error("Failed to connect to D-Bus", "error", err)
		return nil, fmt.Errorf("failed to connect to D-Bus: %w", err)
	}

	return &System{
		config:       config,
		latestHashes: make(map[string]struct{}),
		conn:         conn,
	}, nil
}

func (s *System) Send(n *notifications.Notification) error {
	// Create notification hash
	var title = n.Title
	var message = n.Message
	var iconBytes = n.IconBytes
	hash := s.createHash(title, message, iconBytes)

	// Check if we should show this notification
	if s.shouldShowNotification(title, message, hash) {
		// Add to latest hashes
		s.mu.Lock()
		if s.config.ListSizeDuplicates > 0 {
			// Keep only the latest N hashes
			if len(s.latestHashes) >= s.config.ListSizeDuplicates {
				// Remove oldest hash (simplified - in real implementation would need proper queue)
				for k := range s.latestHashes {
					delete(s.latestHashes, k)
					break
				}
			}
			s.latestHashes[string(hash)] = struct{}{}
		}
		s.mu.Unlock()

		// Create and show notification
		notif := &notifications.Notification{
			Title:     title,
			Message:   message,
			IconBytes: iconBytes,
		}

		return s.showDBusNotification(notif)
	}

	return nil
}

func (s *System) createHash(title, message string, iconBytes []byte) []byte {
	h := sha256.New()
	h.Write([]byte(title))
	h.Write([]byte(message))
	if iconBytes != nil {
		h.Write(iconBytes)
	}
	return h.Sum(nil)
}

func (s *System) shouldShowNotification(title, message string, hash []byte) bool {
	// Check if title is in ignore list
	for _, ignoreTitle := range s.config.IgnoreTitles {
		if title == ignoreTitle {
			return true // Show notifications with ignored titles regardless of duplicates
		}
	}

	// Check for keywords to ignore in title
	for _, keyword := range s.config.KeywordsToIgnore {
		if keyword != "" && contains(title, keyword) {
			return false
		}
	}

	// Check regexes in title
	for _, regexStr := range s.config.RegexesToIgnoreTitle {
		if regexStr != "" {
			if match, _ := regexp.MatchString(regexStr, title); match {
				return false
			}
		}
	}

	// Check regexes in content
	for _, regexStr := range s.config.RegexesToIgnoreContent {
		if regexStr != "" {
			if match, _ := regexp.MatchString(regexStr, message); match {
				return false
			}
		}
	}

	// Check for duplicates
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.config.ListSizeDuplicates > 0 {
		_, exists := s.latestHashes[string(hash)]
		return !exists
	}

	return true
}

func (s *System) showDBusNotification(notif *notifications.Notification) error {
	// Create D-Bus notification
	obj := s.conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")

	call := obj.Call("org.freedesktop.Notifications.Notify", 0,
		"AN2Linux",                           // app_name
		uint32(0),                            // replaces_id
		"",                                   // app_icon
		notif.Title,                          // summary
		notif.Message,                        // body
		[]string{},                           // actions
		map[string]dbus.Variant{},            // hints
		uint32(s.config.TimeoutSeconds*1000), // expire_timeout
	)

	if call.Err != nil {
		return fmt.Errorf("failed to show notification: %w", call.Err)
	}

	return nil
}
