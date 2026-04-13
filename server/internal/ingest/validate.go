package ingest

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrValidation indicates semantic contract violations after successful JSON decode.
var ErrValidation = errors.New("validation")

// Validate applies contract rules (trimmed non-empty strings, metadata is object).
func Validate(p *RawPayload) error {
	if p == nil {
		return fmt.Errorf("%w: nil payload", ErrValidation)
	}
	sn := strings.TrimSpace(p.SystemName)
	oid := strings.TrimSpace(p.ObjectID)
	en := strings.TrimSpace(p.EventName)
	if sn == "" {
		return fmt.Errorf("%w: system_name empty or whitespace only", ErrValidation)
	}
	if oid == "" {
		return fmt.Errorf("%w: object_id empty or whitespace only", ErrValidation)
	}
	if en == "" {
		return fmt.Errorf("%w: event_name empty or whitespace only", ErrValidation)
	}
	if len(p.Metadata) == 0 {
		return fmt.Errorf("%w: metadata missing or null", ErrValidation)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(p.Metadata, &obj); err != nil {
		return fmt.Errorf("%w: metadata must be a JSON object: %v", ErrValidation, err)
	}
	p.SystemName = sn
	p.ObjectID = oid
	p.EventName = en
	return nil
}
