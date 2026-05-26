package contract

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"test-trends/internal/normalizer"
)

var ErrInvalidEvent = errors.New("invalid search event")

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

func (e ValidationError) Is(target error) bool {
	return target == ErrInvalidEvent
}

func DecodeAndValidateSearchEvent(data []byte, now time.Time) (ValidatedSearchEvent, error) {
	var event SearchEvent
	if err := json.Unmarshal(data, &event); err != nil {
		return ValidatedSearchEvent{}, fmt.Errorf("%w: decode json: %w", ErrInvalidEvent, err)
	}
	return ValidateSearchEvent(event, now)
}

func ValidateSearchEvent(event SearchEvent, now time.Time) (ValidatedSearchEvent, error) {
	event.EventID = strings.TrimSpace(event.EventID)
	event.Timestamp = strings.TrimSpace(event.Timestamp)
	event.SessionID = strings.TrimSpace(event.SessionID)
	event.IPHash = strings.TrimSpace(event.IPHash)
	event.UserID = strings.TrimSpace(event.UserID)

	if event.EventID == "" {
		return ValidatedSearchEvent{}, ValidationError{Field: "event_id", Message: "required"}
	}

	normalizedQuery := normalizer.NormalizeQuery(event.Query)
	if normalizedQuery == "" {
		return ValidatedSearchEvent{}, ValidationError{Field: "query", Message: "required"}
	}
	if normalizer.QueryLength(normalizedQuery) > normalizer.MaxQueryLength {
		return ValidatedSearchEvent{}, ValidationError{Field: "query", Message: "must be at most 256 characters"}
	}

	if event.Timestamp == "" {
		return ValidatedSearchEvent{}, ValidationError{Field: "timestamp", Message: "required"}
	}
	timestamp, err := time.Parse(time.RFC3339Nano, event.Timestamp)
	if err != nil {
		return ValidatedSearchEvent{}, ValidationError{Field: "timestamp", Message: "must be RFC3339 or RFC3339Nano"}
	}
	if timestamp.After(now) {
		return ValidatedSearchEvent{}, ValidationError{Field: "timestamp", Message: "must not be in the future"}
	}

	if event.SessionID == "" {
		return ValidatedSearchEvent{}, ValidationError{Field: "session_id", Message: "required"}
	}
	if event.IPHash == "" {
		return ValidatedSearchEvent{}, ValidationError{Field: "ip_hash", Message: "required"}
	}

	event.Query = normalizedQuery

	return ValidatedSearchEvent{
		SearchEvent:     event,
		NormalizedQuery: normalizedQuery,
	}, nil
}
