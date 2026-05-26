package contract

type SearchEvent struct {
	EventID   string `json:"event_id"`
	Query     string `json:"query"`
	Timestamp string `json:"timestamp"`
	SessionID string `json:"session_id"`
	IPHash    string `json:"ip_hash"`
	UserID    string `json:"user_id,omitempty"`
}

type ValidatedSearchEvent struct {
	SearchEvent
	NormalizedQuery string
}
