package httpapi

import "net/http"

func NewRouter(handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/trends", handler.getTrends)
	mux.HandleFunc("GET /api/v1/stop-words", handler.listStopWords)
	mux.HandleFunc("POST /api/v1/stop-words", handler.createStopWord)
	mux.HandleFunc("DELETE /api/v1/stop-words/{id}", handler.deleteStopWord)
	mux.HandleFunc("GET /healthz", handler.health)
	mux.Handle("GET /metrics", handler.metrics.Handler())

	return handler.metrics.Middleware(mux)
}
