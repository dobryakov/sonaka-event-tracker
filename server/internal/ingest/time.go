package ingest

import (
	"strings"
	"time"
)

// ResolveEventTime returns client time if event_time is a valid RFC 3339 string; otherwise server receive time (UTC).
func ResolveEventTime(client *string, received time.Time) time.Time {
	if client == nil {
		return received.UTC()
	}
	s := strings.TrimSpace(*client)
	if s == "" {
		return received.UTC()
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC()
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC()
	}
	return received.UTC()
}
