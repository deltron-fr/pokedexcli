package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cEntry   map[string]cacheEntry
	mu       sync.Mutex
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	m := make(map[string]cacheEntry)
	cache := Cache{cEntry: m, interval: interval}

	go cache.reapLoop()
	return &cache

}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cEntry := cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
	c.cEntry[key] = cEntry

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, exists := c.cEntry[key]
	if !exists {
		return nil, false
	}

	return value.val, true
}

func (c *Cache) reapLoop() {

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for t := range ticker.C {
		c.mu.Lock()
		for k, v := range c.cEntry {
			elapsed := t.Sub(v.createdAt)

			if elapsed > c.interval {
				delete(c.cEntry, k)
			}
		}
		c.mu.Unlock()
	}
}
