package abuse

import (
	"sync"
	"time"
)

type Config struct {
	SessionLimit int
	UserLimit    int
	IPLimit      int
	Window       time.Duration
}

type Event struct {
	Query     string
	SessionID string
	UserID    string
	IPHash    string
}

type Limiter struct {
	mu sync.Mutex

	cfg  Config
	hits map[string][]time.Time
}

func NewLimiter(cfg Config) *Limiter {
	return &Limiter{
		cfg:  cfg,
		hits: make(map[string][]time.Time),
	}
}

func (l *Limiter) Allow(event Event, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	keys := l.keys(event)
	for _, key := range keys {
		limit := l.limitForKey(key)
		if limit <= 0 {
			continue
		}
		l.hits[key] = keepRecent(l.hits[key], now.Add(-l.cfg.Window))
		if len(l.hits[key]) >= limit {
			return false
		}
	}

	for _, key := range keys {
		limit := l.limitForKey(key)
		if limit <= 0 {
			continue
		}
		l.hits[key] = append(l.hits[key], now)
	}

	return true
}

func (l *Limiter) keys(event Event) []string {
	keys := []string{
		"session\x00" + event.Query + "\x00" + event.SessionID,
		"ip\x00" + event.Query + "\x00" + event.IPHash,
	}
	if event.UserID != "" {
		keys = append(keys, "user\x00"+event.Query+"\x00"+event.UserID)
	}
	return keys
}

func (l *Limiter) limitForKey(key string) int {
	switch {
	case len(key) >= len("session\x00") && key[:len("session\x00")] == "session\x00":
		return l.cfg.SessionLimit
	case len(key) >= len("user\x00") && key[:len("user\x00")] == "user\x00":
		return l.cfg.UserLimit
	case len(key) >= len("ip\x00") && key[:len("ip\x00")] == "ip\x00":
		return l.cfg.IPLimit
	default:
		return 0
	}
}

func keepRecent(times []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(times) && !times[idx].After(cutoff) {
		idx++
	}
	if idx == 0 {
		return times
	}
	if idx == len(times) {
		return times[:0]
	}
	copy(times, times[idx:])
	return times[:len(times)-idx]
}
