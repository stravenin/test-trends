package aggregator

import (
	"testing"
	"time"
)

func TestAggregatorAddAndTopOrder(t *testing.T) {
	a := newTestAggregator(t)
	now := time.Unix(100, 0)

	a.Add("iphone", now)
	a.Add("krossovki", now)
	a.Add("iphone", now)
	a.Add("avocado", now)
	a.Add("avocado", now)

	snapshot := a.RebuildTopSnapshot(now, 10)
	want := []TopItem{
		{Query: "avocado", Count: 2},
		{Query: "iphone", Count: 2},
		{Query: "krossovki", Count: 1},
	}
	assertTopItems(t, snapshot.Items, want)
}

func TestAggregatorRotatesTargetBucket(t *testing.T) {
	a := newTestAggregator(t)

	a.Add("iphone", time.Unix(100, 0))
	a.Add("iphone", time.Unix(160, 0))

	snapshot := a.RebuildTopSnapshot(time.Unix(160, 0), 10)
	want := []TopItem{{Query: "iphone", Count: 1}}
	assertTopItems(t, snapshot.Items, want)
}

func TestAggregatorExpiredDataDisappears(t *testing.T) {
	a := newTestAggregator(t)

	a.Add("old", time.Unix(100, 0))
	a.Add("fresh", time.Unix(155, 0))

	snapshot := a.RebuildTopSnapshot(time.Unix(161, 0), 10)
	want := []TopItem{{Query: "fresh", Count: 1}}
	assertTopItems(t, snapshot.Items, want)
}

func TestAggregatorSnapshotGeneratedAt(t *testing.T) {
	a := newTestAggregator(t)
	now := time.Date(2026, 5, 24, 12, 0, 0, 0, time.FixedZone("test", 3*60*60))

	snapshot := a.RebuildTopSnapshot(now, 10)
	if !snapshot.GeneratedAt.Equal(now.UTC()) {
		t.Fatalf("GeneratedAt = %v, want %v", snapshot.GeneratedAt, now.UTC())
	}
}

func TestAggregatorLimitBehavior(t *testing.T) {
	a := newTestAggregator(t)
	now := time.Unix(100, 0)

	a.Add("a", now)
	a.Add("b", now)
	a.RebuildTopSnapshot(now, 10)

	got := a.GetSnapshot(1).Items
	want := []TopItem{{Query: "a", Count: 1}}
	assertTopItems(t, got, want)

	got = a.GetSnapshot(100).Items
	want = []TopItem{{Query: "a", Count: 1}, {Query: "b", Count: 1}}
	assertTopItems(t, got, want)
}

func TestAggregatorSnapshotFilter(t *testing.T) {
	a := newTestAggregator(t)
	now := time.Unix(100, 0)

	a.Add("casino", now)
	a.Add("iphone", now)

	snapshot := a.RebuildTopSnapshot(now, 10, func(query string) bool {
		return query != "casino"
	})

	want := []TopItem{{Query: "iphone", Count: 1}}
	assertTopItems(t, snapshot.Items, want)
}

func newTestAggregator(t *testing.T) *Aggregator {
	t.Helper()

	a, err := New(time.Minute, 5*time.Second)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return a
}

func assertTopItems(t *testing.T, got, want []TopItem) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d; got=%v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %+v, want %+v; got=%v", i, got[i], want[i], got)
		}
	}
}
