package contract

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestValidateSearchEvent(t *testing.T) {
	now := time.Date(2026, 5, 24, 12, 30, 45, 0, time.UTC)

	event := SearchEvent{
		EventID:   "evt_1",
		Query:     " IPhone   17 ",
		Timestamp: now.Format(time.RFC3339Nano),
		SessionID: "sess_1",
		IPHash:    "sha256:test",
	}

	got, err := ValidateSearchEvent(event, now)
	if err != nil {
		t.Fatalf("ValidateSearchEvent() error = %v", err)
	}
	if got.NormalizedQuery != "iphone 17" {
		t.Fatalf("NormalizedQuery = %q, want %q", got.NormalizedQuery, "iphone 17")
	}
}

func TestValidateSearchEventInvalid(t *testing.T) {
	now := time.Date(2026, 5, 24, 12, 30, 45, 0, time.UTC)

	tests := []struct {
		name  string
		event SearchEvent
	}{
		{
			name: "missing event id",
			event: SearchEvent{
				Query:     "iphone",
				Timestamp: now.Format(time.RFC3339Nano),
				SessionID: "sess_1",
				IPHash:    "sha256:test",
			},
		},
		{
			name: "empty normalized query",
			event: SearchEvent{
				EventID:   "evt_1",
				Query:     "   ",
				Timestamp: now.Format(time.RFC3339Nano),
				SessionID: "sess_1",
				IPHash:    "sha256:test",
			},
		},
		{
			name: "too long query",
			event: SearchEvent{
				EventID:   "evt_1",
				Query:     strings.Repeat("a", 257),
				Timestamp: now.Format(time.RFC3339Nano),
				SessionID: "sess_1",
				IPHash:    "sha256:test",
			},
		},
		{
			name: "future timestamp",
			event: SearchEvent{
				EventID:   "evt_1",
				Query:     "iphone",
				Timestamp: now.Add(time.Second).Format(time.RFC3339Nano),
				SessionID: "sess_1",
				IPHash:    "sha256:test",
			},
		},
		{
			name: "missing session",
			event: SearchEvent{
				EventID:   "evt_1",
				Query:     "iphone",
				Timestamp: now.Format(time.RFC3339Nano),
				IPHash:    "sha256:test",
			},
		},
		{
			name: "missing ip hash",
			event: SearchEvent{
				EventID:   "evt_1",
				Query:     "iphone",
				Timestamp: now.Format(time.RFC3339Nano),
				SessionID: "sess_1",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ValidateSearchEvent(tt.event, now)
			if err == nil {
				t.Fatal("ValidateSearchEvent() error = nil, want invalid event error")
			}
			if !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("error %v does not match ErrInvalidEvent", err)
			}
		})
	}
}
