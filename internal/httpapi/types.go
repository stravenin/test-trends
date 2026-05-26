package httpapi

import (
	"time"

	"test-trends/internal/aggregator"
	"test-trends/internal/stoplist"
)

type trendsResponse struct {
	GeneratedAt time.Time            `json:"generated_at"`
	Limit       int                  `json:"limit"`
	Items       []aggregator.TopItem `json:"items"`
}

type stopWordsResponse struct {
	Items []stoplist.Word `json:"items"`
}

type createStopWordRequest struct {
	Word string `json:"word"`
}

type healthResponse struct {
	Status string `json:"status"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
