package ingest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

// Errors returned by the decode step.
var (
	ErrPayloadTooLarge = errors.New("payload exceeds configured maximum")
	ErrNotUTF8         = errors.New("payload is not valid UTF-8")
	ErrTrailingData    = errors.New("trailing data after JSON object")
)

// RawPayload is the JSON shape after syntactic decode (before semantic validation).
type RawPayload struct {
	SystemName string `json:"system_name"`
	ObjectID   string          `json:"object_id"`
	EventName  string          `json:"event_name"`
	Metadata   json.RawMessage `json:"metadata"`
	EventTime  *string         `json:"event_time"`
}

// DecodePayload enforces size limit, UTF-8, exactly one JSON object, and no unknown keys.
func DecodePayload(payload []byte, maxBytes int) (*RawPayload, error) {
	if len(payload) > maxBytes {
		return nil, ErrPayloadTooLarge
	}
	if !utf8.Valid(payload) {
		return nil, ErrNotUTF8
	}
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	var p RawPayload
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("json: %w", err)
	}
	var extra json.RawMessage
	switch err := dec.Decode(&extra); err {
	case io.EOF:
		return &p, nil
	case nil:
		return nil, ErrTrailingData
	default:
		return nil, fmt.Errorf("json: %w", err)
	}
}
