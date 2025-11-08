package server

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"

	"an2linuxserver/internal/config"
	"an2linuxserver/internal/notifications"
	"an2linuxserver/internal/notifier"
)

const (
	PairRequest      = 0x00
	NotificationConn = 0x01
	DenyPairing      = 0x02
	AcceptPairing    = 0x03

	FlagIncludeTitle   = 0x01
	FlagIncludeMessage = 0x02
	FlagIncludeIcon    = 0x04
)

type Server struct {
	config    *config.Config
	notif     notifier.Notifier
	tcpServer *tcpServer
	tlsConfig *tls.Config
	certPool  *x509.CertPool
	mu        sync.RWMutex
}

type tcpServer struct {
	listener net.Listener
	handler  *tcpHandler
}

type tcpHandler struct {
	server *Server
	conn   net.Conn
}

// Bluetooth support removed

func New(cfg *config.Config, notif notifier.Notifier) (*Server, error) {
	// Initialize TLS configuration
	tlsConfig, err := createTLSConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to create TLS config: %w", err)
	}

	// Create server
	srv := &Server{
		config:    cfg,
		notif:     notif,
		tlsConfig: tlsConfig,
	}

	// Initialize TCP server if enabled
	if cfg.TCP.ServerEnabled {
		srv.tcpServer = &tcpServer{
			handler: &tcpHandler{server: srv},
		}
	}

	// Bluetooth support removed

	return srv, nil
}

func createTLSConfig() (*tls.Config, error) {
	// This is a simplified TLS config
	// In a real implementation, we would load certificates and configure properly
	return &tls.Config{
		MinVersion:               tls.VersionTLS12,
		CurvePreferences:         []tls.CurveID{tls.X25519, tls.CurveP256},
		PreferServerCipherSuites: true,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
		},
	}, nil
}

func (s *Server) Start() error {
	var startErr error

	// Start TCP server
	if s.tcpServer != nil {
		if err := s.startTCPServer(); err != nil {
			startErr = fmt.Errorf("TCP server error: %w", startErr)
			slog.Error("Failed to start TCP server", "error", err)
		}
	}

	// Bluetooth support removed

	if startErr != nil {
		return startErr
	}

	slog.Info("Server started successfully")
	return nil
}

func (s *Server) startTCPServer() error {
	addr := fmt.Sprintf(":%d", s.config.TCP.Port)

	// Create listener
	listener, err := net.Listen("tcp6", addr)
	if err != nil {
		// Fallback to IPv4 if IPv6 fails
		listener, err = net.Listen("tcp4", addr)
		if err != nil {
			return fmt.Errorf("failed to listen on port %d: %w", s.config.TCP.Port, err)
		}
	}

	s.tcpServer.listener = listener

	// Start accepting connections
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				slog.Error("TCP accept error", "error", err)
				continue
			}

			// Handle connection in goroutine
			go s.tcpServer.handler.handleConnection(conn)
		}
	}()

	slog.Info("TCP server listening", "port", s.config.TCP.Port)
	return nil
}

// Bluetooth support removed

func (s *Server) Stop() error {
	var stopErr error

	// Stop TCP server
	if s.tcpServer != nil && s.tcpServer.listener != nil {
		if err := s.tcpServer.listener.Close(); err != nil {
			stopErr = fmt.Errorf("TCP server stop error: %w", stopErr)
		}
	}

	// Bluetooth support removed

	slog.Info("Server stopped")
	return stopErr
}

func (h *tcpHandler) handleConnection(conn net.Conn) {
	defer conn.Close()

	// Set timeout
	conn.SetDeadline(time.Now().Add(30 * time.Second))

	// Read connection type
	buf := make([]byte, 1)
	if _, err := conn.Read(buf); err != nil {
		slog.Error("Failed to read connection type", "error", err)
		return
	}

	connType := buf[0]

	switch connType {
	case PairRequest:
		h.handlePairRequest(conn)
	case NotificationConn:
		h.handleNotificationConnection(conn)
	default:
		slog.Error("Unknown connection type", "type", connType)
	}
}

func (h *tcpHandler) handlePairRequest(conn net.Conn) {
	slog.Info("Handling pair request")

	// Create TLS server
	tlsConn := tls.Server(conn, h.server.tlsConfig)
	defer tlsConn.Close()

	// Read client certificate size
	buf := make([]byte, 4)
	if _, err := tlsConn.Read(buf); err != nil {
		slog.Error("Failed to read certificate size", "error", err)
		return
	}

	certSize := int(binary.BigEndian.Uint32(buf))

	// Read client certificate
	certBytes := make([]byte, certSize)
	if _, err := tlsConn.Read(certBytes); err != nil {
		slog.Error("Failed to read certificate", "error", err)
		return
	}

	// Calculate and display hash
	hash := calculateHash(certBytes, h.server.getServerCertDER())
	displayHash(hash)

	// Prompt for user input
	accepted := h.promptUserInput()

	// Send response
	if accepted {
		tlsConn.Write([]byte{AcceptPairing})
		h.addAuthorizedCert(certBytes)
	} else {
		tlsConn.Write([]byte{DenyPairing})
	}
}

func (h *tcpHandler) handleNotificationConnection(conn net.Conn) {
	slog.Info("Handling notification connection")

	// Create TLS server
	tlsConn := tls.Server(conn, h.server.tlsConfig)
	defer tlsConn.Close()

	// Read notification flags
	buf := make([]byte, 1)
	if _, err := tlsConn.Read(buf); err != nil {
		slog.Error("Failed to read notification flags", "error", err)
		return
	}

	flags := buf[0]

	// Parse notification data
	title, message, iconBytes, err := h.parseNotificationData(tlsConn, flags)
	if err != nil {
		slog.Error("Failed to parse notification data", "error", err)
		return
	}

	// Show notification
	var n = notifications.NewNotification(title, message, iconBytes)
	if err := h.server.notif.Send(n); err != nil {
		slog.Error("Failed to send notification", "error", err)
	}
}

func (h *tcpHandler) parseNotificationData(conn net.Conn, flags byte) (string, string, []byte, error) {
	var title, message string
	var iconBytes []byte

	hasTitle := (flags & FlagIncludeTitle) != 0
	hasMessage := (flags & FlagIncludeMessage) != 0
	hasIcon := (flags & FlagIncludeIcon) != 0

	if hasTitle || hasMessage {
		// Read title and message size
		buf := make([]byte, 4)
		if _, err := conn.Read(buf); err != nil {
			return "", "", nil, fmt.Errorf("failed to read title/message size: %w", err)
		}

		size := int(binary.BigEndian.Uint32(buf))

		// Read title and message
		data := make([]byte, size)
		if _, err := conn.Read(data); err != nil {
			return "", "", nil, fmt.Errorf("failed to read title/message: %w", err)
		}

		// Parse title and message
		parts := splitData(string(data))
		if len(parts) >= 1 && hasTitle {
			title = parts[0]
		}
		if len(parts) >= 2 && hasMessage {
			message = parts[1]
		}
	}

	if hasIcon {
		// Read icon size
		buf := make([]byte, 4)
		if _, err := conn.Read(buf); err != nil {
			return "", "", nil, fmt.Errorf("failed to read icon size: %w", err)
		}

		size := int(binary.BigEndian.Uint32(buf))

		// Read icon
		iconBytes = make([]byte, size)
		if _, err := conn.Read(iconBytes); err != nil {
			return "", "", nil, fmt.Errorf("failed to read icon: %w", err)
		}
	}

	return title, message, iconBytes, nil
}

func (h *tcpHandler) promptUserInput() bool {
	// Placeholder for user input prompt
	// In a real implementation, this would interact with the user
	fmt.Print("Enter 'yes' to accept pairing or 'no' to deny: ")

	// For now, automatically accept
	return true
}

func (h *tcpHandler) addAuthorizedCert(certBytes []byte) {
	// Placeholder for adding certificate to authorized list
	slog.Info("Adding certificate to authorized list")
}

func (s *Server) getServerCertDER() []byte {
	// Placeholder for getting server certificate DER
	return []byte{}
}
