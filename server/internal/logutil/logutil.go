package logutil

import (
	"context"
	"encoding/hex"
	"log/slog"
	"os"
)

var logger *slog.Logger

func init() {
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
}

// Logger returns the shared structured logger.
func Logger() *slog.Logger {
	return logger
}

// Accept logs successful ingestion at info level.
func Accept(ctx context.Context, remote string, systemName, objectID, eventName string) {
	logger.InfoContext(ctx, "event_accepted",
		"remote", remote,
		"system_name", systemName,
		"object_id", objectID,
		"event_name", eventName,
	)
}

// Reject logs a rejected datagram with reason and optional fields.
func Reject(ctx context.Context, remote, reason string, attrs ...any) {
	args := append([]any{"remote", remote, "reason", reason}, attrs...)
	logger.WarnContext(ctx, "event_rejected", args...)
}

// PayloadDigest returns a short hex prefix of payload for diagnostics (not full body).
func PayloadDigest(p []byte, maxPrefix int) string {
	if maxPrefix <= 0 {
		maxPrefix = 16
	}
	n := len(p)
	if n > maxPrefix {
		n = maxPrefix
	}
	return hex.EncodeToString(p[:n])
}
