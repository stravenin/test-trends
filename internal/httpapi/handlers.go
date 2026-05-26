package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"test-trends/internal/aggregator"
	"test-trends/internal/metrics"
	"test-trends/internal/stoplist"
)

const (
	defaultLimit = 10
)

type Handler struct {
	aggregator *aggregator.Aggregator
	stopWords  *stoplist.Service
	maxTop     int
	metrics    *metrics.Metrics
}

func NewHandler(agg *aggregator.Aggregator, stopWords *stoplist.Service, maxTop int, metrics *metrics.Metrics) *Handler {
	return &Handler{
		aggregator: agg,
		stopWords:  stopWords,
		maxTop:     maxTop,
		metrics:    metrics,
	}
}

func (h *Handler) getTrends(w http.ResponseWriter, r *http.Request) {
	limit, ok := h.parseLimit(w, r)
	if !ok {
		return
	}

	snapshot := h.aggregator.GetSnapshot(limit)
	writeJSON(w, http.StatusOK, trendsResponse{
		GeneratedAt: snapshot.GeneratedAt,
		Limit:       limit,
		Items:       snapshot.Items,
	})
}

func (h *Handler) listStopWords(w http.ResponseWriter, r *http.Request) {
	words, err := h.stopWords.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}
	if words == nil {
		words = []stoplist.Word{}
	}

	writeJSON(w, http.StatusOK, stopWordsResponse{Items: words})
}

func (h *Handler) createStopWord(w http.ResponseWriter, r *http.Request) {
	var req createStopWordRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_STOP_WORD", "word must not be empty and must be at most 256 characters")
		return
	}

	word, err := h.stopWords.Add(r.Context(), req.Word)
	if err != nil {
		switch {
		case errors.Is(err, stoplist.ErrInvalidWord):
			writeError(w, http.StatusBadRequest, "INVALID_STOP_WORD", "word must not be empty and must be at most 256 characters")
		case errors.Is(err, stoplist.ErrAlreadyExists):
			writeError(w, http.StatusConflict, "STOP_WORD_ALREADY_EXISTS", "stop word already exists")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, word)
}

func (h *Handler) deleteStopWord(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "INVALID_STOP_WORD_ID", "stop word id must be an integer")
		return
	}

	if err := h.stopWords.Delete(r.Context(), id); err != nil {
		if errors.Is(err, stoplist.ErrNotFound) {
			writeError(w, http.StatusNotFound, "STOP_WORD_NOT_FOUND", "stop word not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

func (h *Handler) parseLimit(w http.ResponseWriter, r *http.Request) (int, bool) {
	rawLimit := r.URL.Query().Get("limit")
	if rawLimit == "" {
		return defaultLimit, true
	}

	limit, err := strconv.Atoi(rawLimit)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be an integer")
		return 0, false
	}
	if limit < 1 || limit > h.maxTop {
		writeError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be between 1 and 100")
		return 0, false
	}

	return limit, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	writeJSON(w, status, errorResponse{
		Error: apiError{
			Code:    code,
			Message: message,
		},
	})
}
