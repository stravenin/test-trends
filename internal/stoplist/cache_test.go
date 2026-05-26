package stoplist

import (
	"testing"
	"time"
)

func TestCacheContainsSubstring(t *testing.T) {
	cache := NewCache()
	cache.Replace([]Word{
		{ID: 1, Word: "казино", CreatedAt: time.Now()},
	})

	tests := []struct {
		query string
		want  bool
	}{
		{query: "казино", want: true},
		{query: "онлайн казино", want: true},
		{query: "лучшее казино", want: true},
		{query: "iphone 17", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got := cache.Contains(tt.query)
			if got != tt.want {
				t.Fatalf("Contains(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

func TestCacheAddDelete(t *testing.T) {
	cache := NewCache()
	cache.Add(Word{ID: 1, Word: "casino"})

	if !cache.Contains("online casino") {
		t.Fatal("cache does not contain added word")
	}

	cache.Delete(1)
	if cache.Contains("online casino") {
		t.Fatal("cache still contains deleted word")
	}
}
