package abuse

import (
	"testing"
	"time"
)

func TestLimiterSessionLimitCutsFourthEvent(t *testing.T) {
	limiter := newTestLimiter()
	now := time.Unix(100, 0)
	event := Event{Query: "iphone", SessionID: "sess_1", IPHash: "ip_1"}

	for i := 0; i < 3; i++ {
		if !limiter.Allow(event, now.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("event %d rejected, want allowed", i+1)
		}
	}
	if limiter.Allow(event, now.Add(3*time.Second)) {
		t.Fatal("4th event allowed, want rejected")
	}
}

func TestLimiterUserLimitCutsSixthEvent(t *testing.T) {
	limiter := newTestLimiter()
	now := time.Unix(100, 0)

	for i := 0; i < 5; i++ {
		event := Event{Query: "iphone", SessionID: "sess_" + string(rune('a'+i)), UserID: "user_1", IPHash: "ip_1"}
		if !limiter.Allow(event, now.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("event %d rejected, want allowed", i+1)
		}
	}

	event := Event{Query: "iphone", SessionID: "sess_z", UserID: "user_1", IPHash: "ip_1"}
	if limiter.Allow(event, now.Add(5*time.Second)) {
		t.Fatal("6th user event allowed, want rejected")
	}
}

func TestLimiterIPLimitCutsTwentyFirstEvent(t *testing.T) {
	limiter := newTestLimiter()
	now := time.Unix(100, 0)

	for i := 0; i < 20; i++ {
		event := Event{Query: "iphone", SessionID: "sess_" + string(rune('a'+i)), IPHash: "ip_1"}
		if !limiter.Allow(event, now.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("event %d rejected, want allowed", i+1)
		}
	}

	event := Event{Query: "iphone", SessionID: "sess_z", IPHash: "ip_1"}
	if limiter.Allow(event, now.Add(20*time.Second)) {
		t.Fatal("21st ip event allowed, want rejected")
	}
}

func TestLimiterAllowsAfterWindow(t *testing.T) {
	limiter := newTestLimiter()
	now := time.Unix(100, 0)
	event := Event{Query: "iphone", SessionID: "sess_1", IPHash: "ip_1"}

	for i := 0; i < 3; i++ {
		if !limiter.Allow(event, now.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("event %d rejected, want allowed", i+1)
		}
	}

	if !limiter.Allow(event, now.Add(31*time.Second)) {
		t.Fatal("event after window rejected, want allowed")
	}
}

func TestLimiterRejectedEventDoesNotExtendWindow(t *testing.T) {
	limiter := newTestLimiter()
	now := time.Unix(100, 0)
	event := Event{Query: "iphone", SessionID: "sess_1", IPHash: "ip_1"}

	for i := 0; i < 3; i++ {
		if !limiter.Allow(event, now.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("event %d rejected, want allowed", i+1)
		}
	}
	if limiter.Allow(event, now.Add(3*time.Second)) {
		t.Fatal("4th event allowed, want rejected")
	}
	if !limiter.Allow(event, now.Add(31*time.Second)) {
		t.Fatal("event after original window rejected, rejected event likely extended the window")
	}
}

func newTestLimiter() *Limiter {
	return NewLimiter(Config{
		SessionLimit: 3,
		UserLimit:    5,
		IPLimit:      20,
		Window:       30 * time.Second,
	})
}
