package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// Event is a row to insert into tracking_events.
type Event struct {
	SystemName string
	ObjectID   string
	EventName  string
	Metadata   json.RawMessage
	EventTime  time.Time
}

// EventStore persists tracking events.
type EventStore struct {
	db *sql.DB
}

// New creates an EventStore.
func New(db *sql.DB) *EventStore {
	return &EventStore{db: db}
}

// Insert inserts one event. event_time is stored in UTC.
func (s *EventStore) Insert(ctx context.Context, e Event) error {
	if s.db == nil {
		return fmt.Errorf("nil db")
	}
	meta := string(e.Metadata)
	if meta == "" {
		meta = "{}"
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO tracking_events (system_name, object_id, event_name, metadata, event_time)
		 VALUES (?, ?, ?, ?, ?)`,
		e.SystemName, e.ObjectID, e.EventName, meta, e.EventTime.UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert tracking_events: %w", err)
	}
	return nil
}
