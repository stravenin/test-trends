package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"test-trends/internal/aggregator"
	"test-trends/internal/metrics"
	"test-trends/internal/stoplist"
)

func TestGetTrendsInvalidLimit(t *testing.T) {
	handler := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trends?limit=abc", nil)
	rec := httptest.NewRecorder()

	handler.getTrends(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if !strings.Contains(rec.Body.String(), "limit must be an integer") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func TestGetTrendsLimitTooLarge(t *testing.T) {
	handler := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trends?limit=101", nil)
	rec := httptest.NewRecorder()

	handler.getTrends(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestGetTrends(t *testing.T) {
	handler := newTestHandler(t)
	now := time.Unix(100, 0)
	handler.aggregator.Add("iphone", now)
	handler.aggregator.RebuildTopSnapshot(now, 100)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/trends?limit=10", nil)
	rec := httptest.NewRecorder()

	handler.getTrends(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), `"query":"iphone"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

func BenchmarkGetTrends(b *testing.B) {
	handler := newTestHandlerForBench(b)
	now := time.Unix(100, 0)
	for i := range 100 {
		handler.aggregator.Add("query "+strconv.Itoa(i), now)
	}
	handler.aggregator.RebuildTopSnapshot(now, 100)

	b.ReportAllocs()
	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/trends?limit=10", nil)
		rec := httptest.NewRecorder()
		handler.getTrends(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	}
}

func newTestHandler(t *testing.T) *Handler {
	t.Helper()

	agg, err := aggregator.New(5*time.Minute, 5*time.Second)
	if err != nil {
		t.Fatalf("aggregator.New() error = %v", err)
	}

	return NewHandler(agg, stoplist.NewService(nil, stoplist.NewCache()), 100, metrics.New())
}

func newTestHandlerForBench(b *testing.B) *Handler {
	b.Helper()

	agg, err := aggregator.New(5*time.Minute, 5*time.Second)
	if err != nil {
		b.Fatalf("aggregator.New() error = %v", err)
	}

	return NewHandler(agg, stoplist.NewService(nil, stoplist.NewCache()), 100, metrics.New())
}
