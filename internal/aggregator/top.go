package aggregator

import (
	"cmp"
	"slices"
	"time"
)

type TopItem struct {
	Query string `json:"query"`
	Count int64  `json:"count"`
}

type Snapshot struct {
	GeneratedAt time.Time `json:"generated_at"`
	Items       []TopItem `json:"items"`
}

type SnapshotFilter func(query string) bool

func buildTopK(counts map[string]int64, maxTop int, filters ...SnapshotFilter) []TopItem {
	if maxTop <= 0 {
		return []TopItem{}
	}

	items := make([]TopItem, 0, len(counts))
	for query, count := range counts {
		if count <= 0 {
			continue
		}
		if !passesFilters(query, filters...) {
			continue
		}
		items = append(items, TopItem{Query: query, Count: count})
	}

	slices.SortFunc(items, func(a, b TopItem) int {
		if byCount := cmp.Compare(b.Count, a.Count); byCount != 0 {
			return byCount
		}
		return cmp.Compare(a.Query, b.Query)
	})

	if len(items) > maxTop {
		items = items[:maxTop]
	}

	result := make([]TopItem, len(items))
	copy(result, items)
	return result
}

func passesFilters(query string, filters ...SnapshotFilter) bool {
	for _, filter := range filters {
		if filter != nil && !filter(query) {
			return false
		}
	}
	return true
}
