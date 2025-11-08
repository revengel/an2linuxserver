package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"an2linuxserver/internal/config"
	"an2linuxserver/internal/notifier"
	"an2linuxserver/internal/server"
)

func init() {
	// Set up slog handler with output to stdout
	var handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	})

	var logger = slog.New(handler)
	slog.SetDefault(logger)
}

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize notification system
	notifSystem, err := notifier.NewSystem(notifier.NotificationConfig{
		TimeoutSeconds:         cfg.Notification.TimeoutSeconds,
		ListSizeDuplicates:     cfg.Notification.ListSizeDuplicates,
		IgnoreTitles:           cfg.Notification.IgnoreTitles,
		KeywordsToIgnore:       cfg.Notification.KeywordsToIgnore,
		RegexesToIgnoreTitle:   cfg.Notification.RegexesToIgnoreTitle,
		RegexesToIgnoreContent: cfg.Notification.RegexesToIgnoreContent,
	})
	if err != nil {
		slog.Error("Failed to initialize notification system", "error", err)
		os.Exit(1)
	}

	// Initialize server
	srv, err := server.New(cfg, notifSystem)
	if err != nil {
		slog.Error("Failed to initialize server", "error", err)
		os.Exit(1)
	}

	// Start server
	if err := srv.Start(); err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}

	slog.Info("Server started successfully")

	// Wait for shutdown signal
	waitForShutdown()
}

func waitForShutdown() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGHUP, syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTERM)

	<-sigChan
	slog.Info("Shutting down server...")
}
