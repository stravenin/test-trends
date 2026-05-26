package aggregator

import (
	"fmt"
	"maps"
	"sync"
	"sync/atomic"
	"time"
)

type Aggregator struct {
	mu sync.Mutex

	windowSeconds int64
	bucketSeconds int64
	buckets       []Bucket
	globalCounts  map[string]int64

	topSnapshot atomic.Value
}

func New(window, bucketSize time.Duration) (*Aggregator, error) {
	if window <= 0 {
		return nil, fmt.Errorf("window must be positive")
	}
	if bucketSize <= 0 {
		return nil, fmt.Errorf("bucket size must be positive")
	}
	if window%bucketSize != 0 {
		return nil, fmt.Errorf("window must be divisible by bucket size")
	}

	bucketCount := int(window / bucketSize)
	if bucketCount <= 0 {
		return nil, fmt.Errorf("bucket count must be positive")
	}

	buckets := make([]Bucket, bucketCount)
	for i := range buckets {
		buckets[i].Counts = make(map[string]int64)
	}

	a := &Aggregator{
		windowSeconds: int64(window / time.Second),
		bucketSeconds: int64(bucketSize / time.Second),
		buckets:       buckets,
		globalCounts:  make(map[string]int64),
	}
	a.topSnapshot.Store(Snapshot{Items: []TopItem{}})

	return a, nil
}

func (a *Aggregator) Add(query string, now time.Time) {
	bucketNumber := now.Unix() / a.bucketSeconds
	bucketIdx := int(bucketNumber % int64(len(a.buckets)))
	bucketStart := bucketNumber * a.bucketSeconds

	a.mu.Lock()
	defer a.mu.Unlock()

	b := &a.buckets[bucketIdx]
	if b.StartUnix != bucketStart {
		a.subtractBucketLocked(b)
		b.StartUnix = bucketStart
		b.Counts = make(map[string]int64)
	}

	b.Counts[query]++
	a.globalCounts[query]++
}

func (a *Aggregator) RebuildTopSnapshot(now time.Time, maxTop int, filters ...SnapshotFilter) Snapshot {
	a.mu.Lock()
	a.rotateExpiredBucketsLocked(now)
	countsCopy := maps.Clone(a.globalCounts)
	a.mu.Unlock()

	top := buildTopK(countsCopy, maxTop, filters...)
	snapshot := Snapshot{
		GeneratedAt: now.UTC(),
		Items:       top,
	}
	a.topSnapshot.Store(snapshot)

	return snapshot
}

func (a *Aggregator) GetSnapshot(limit int) Snapshot {
	value := a.topSnapshot.Load()
	if value == nil {
		return Snapshot{Items: []TopItem{}}
	}

	snapshot := value.(Snapshot)
	if limit < 0 {
		limit = 0
	}
	if limit > len(snapshot.Items) {
		limit = len(snapshot.Items)
	}

	items := make([]TopItem, limit)
	copy(items, snapshot.Items[:limit])

	return Snapshot{
		GeneratedAt: snapshot.GeneratedAt,
		Items:       items,
	}
}

func (a *Aggregator) UniqueQueries() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	return len(a.globalCounts)
}

func (a *Aggregator) rotateExpiredBucketsLocked(now time.Time) {
	threshold := now.Unix() - a.windowSeconds

	for i := range a.buckets {
		b := &a.buckets[i]
		if b.StartUnix == 0 {
			continue
		}
		if b.StartUnix < threshold {
			a.subtractBucketLocked(b)
			b.StartUnix = 0
			b.Counts = make(map[string]int64)
		}
	}
}

func (a *Aggregator) subtractBucketLocked(b *Bucket) {
	for query, count := range b.Counts {
		if count <= 0 {
			continue
		}
		current := a.globalCounts[query] - count
		if current <= 0 {
			delete(a.globalCounts, query)
			continue
		}
		a.globalCounts[query] = current
	}
}
