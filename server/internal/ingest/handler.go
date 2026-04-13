package ingest

import (
	"context"
	"errors"
	"time"

	"sonaka/event-tracker/server/internal/logutil"
	"sonaka/event-tracker/server/internal/store"
)

// Handle processes one UDP payload: decode → validate → time → persist.
func Handle(ctx context.Context, st *store.EventStore, remote string, payload []byte, maxBytes int, received time.Time) error {
	p, err := DecodePayload(payload, maxBytes)
	if err != nil {
		rejectDecode(ctx, remote, payload, maxBytes, err)
		return err
	}
	if err := Validate(p); err != nil {
		logutil.Reject(ctx, remote, "validation_failed", "detail", err.Error())
		return err
	}
	ev := store.Event{
		SystemName: p.SystemName,
		ObjectID:   p.ObjectID,
		EventName:  p.EventName,
		Metadata:   p.Metadata,
		EventTime:  ResolveEventTime(p.EventTime, received),
	}
	if err := st.Insert(ctx, ev); err != nil {
		logutil.Logger().ErrorContext(ctx, "event_insert_failed", "remote", remote, "err", err.Error())
		return err
	}
	logutil.Accept(ctx, remote, ev.SystemName, ev.ObjectID, ev.EventName)
	return nil
}

func rejectDecode(ctx context.Context, remote string, payload []byte, maxBytes int, err error) {
	switch {
	case errors.Is(err, ErrPayloadTooLarge):
		logutil.Reject(ctx, remote, "payload_too_large",
			"max_bytes", maxBytes, "actual_bytes", len(payload))
	case errors.Is(err, ErrNotUTF8):
		logutil.Reject(ctx, remote, "invalid_utf8", "byte_length", len(payload))
	case errors.Is(err, ErrTrailingData):
		logutil.Reject(ctx, remote, "trailing_data_after_json", "byte_length", len(payload))
	default:
		logutil.Reject(ctx, remote, "json_decode_failed",
			"detail", err.Error(), "byte_length", len(payload),
			"payload_prefix_hex", logutil.PayloadDigest(payload, 16))
	}
}
