package ingest

import (
	"encoding/json"
	"testing"
	"time"

	"test-trends/internal/abuse"
	"test-trends/internal/aggregator"
	"test-trends/internal/consumer"
	"test-trends/internal/contract"
	"test-trends/internal/metrics"
	"test-trends/internal/stoplist"
)

func TestProcessorAcceptsValidEvent(t *testing.T) {
	processor, agg := newTestProcessor(t, nil)
	now := time.Unix(100, 0).UTC()

	result := processor.Process(t.Context(), mustEventBody(t, contract.SearchEvent{
		EventID:   "evt_1",
		Query:     " IPhone 17 ",
		Timestamp: now.Format(time.RFC3339Nano),
		SessionID: "sess_1",
		IPHash:    "ip_1",
	}), now)

	if result != consumer.ResultAck {
		t.Fatalf("Process() = %v, want %v", result, consumer.ResultAck)
	}

	snapshot := agg.RebuildTopSnapshot(now, 100)
	want := []aggregator.TopItem{{Query: "iphone 17", Count: 1}}
	if len(snapshot.Items) != len(want) || snapshot.Items[0] != want[0] {
		t.Fatalf("snapshot.Items = %v, want %v", snapshot.Items, want)
	}
}

func TestProcessorInvalidEventGoesToDLQ(t *testing.T) {
	processor, _ := newTestProcessor(t, nil)
	now := time.Unix(100, 0).UTC()

	result := processor.Process(t.Context(), []byte("{"), now)
	if result != consumer.ResultInvalid {
		t.Fatalf("Process() = %v, want %v", result, consumer.ResultInvalid)
	}
}

func TestProcessorStopWordFiltered(t *testing.T) {
	processor, agg := newTestProcessor(t, []stoplist.Word{{ID: 1, Word: "casino"}})
	now := time.Unix(100, 0).UTC()

	result := processor.Process(t.Context(), mustEventBody(t, contract.SearchEvent{
		EventID:   "evt_1",
		Query:     "online casino",
		Timestamp: now.Format(time.RFC3339Nano),
		SessionID: "sess_1",
		IPHash:    "ip_1",
	}), now)

	if result != consumer.ResultAck {
		t.Fatalf("Process() = %v, want %v", result, consumer.ResultAck)
	}

	snapshot := agg.RebuildTopSnapshot(now, 100)
	if len(snapshot.Items) != 0 {
		t.Fatalf("snapshot.Items = %v, want empty", snapshot.Items)
	}
}

func newTestProcessor(t *testing.T, words []stoplist.Word) (*Processor, *aggregator.Aggregator) {
	t.Helper()

	agg, err := aggregator.New(5*time.Minute, 5*time.Second)
	if err != nil {
		t.Fatalf("aggregator.New() error = %v", err)
	}
	cache := stoplist.NewCache()
	cache.Replace(words)

	processor := NewProcessor(
		agg,
		stoplist.NewService(nil, cache),
		abuse.NewLimiter(abuse.Config{
			SessionLimit: 3,
			UserLimit:    5,
			IPLimit:      20,
			Window:       30 * time.Second,
		}),
		metrics.New(),
	)
	return processor, agg
}

func mustEventBody(t *testing.T, event contract.SearchEvent) []byte {
	t.Helper()

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	return data
}
