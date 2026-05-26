package stoplist

import (
	"strings"
	"sync"
)

type Cache struct {
	mu sync.RWMutex

	wordsByID map[int64]string
	idsByWord map[string]int64
}

func NewCache() *Cache {
	return &Cache{
		wordsByID: make(map[int64]string),
		idsByWord: make(map[string]int64),
	}
}

func (c *Cache) Replace(words []Word) {
	c.mu.Lock()
	defer c.mu.Unlock()

	clear(c.wordsByID)
	clear(c.idsByWord)
	for _, word := range words {
		c.wordsByID[word.ID] = word.Word
		c.idsByWord[word.Word] = word.ID
	}
}

func (c *Cache) Add(word Word) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.wordsByID[word.ID] = word.Word
	c.idsByWord[word.Word] = word.ID
}

func (c *Cache) Delete(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	word, ok := c.wordsByID[id]
	if !ok {
		return
	}
	delete(c.wordsByID, id)
	delete(c.idsByWord, word)
}

func (c *Cache) Contains(query string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for word := range c.idsByWord {
		if strings.Contains(query, word) {
			return true
		}
	}
	return false
}

func (c *Cache) Allow(query string) bool {
	return !c.Contains(query)
}
