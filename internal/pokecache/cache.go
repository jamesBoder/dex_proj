package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheMap map[string]cacheEntry
	// a mutex to protect concurrent access to the cache
	MU       sync.RWMutex
	duration time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(duration time.Duration) *Cache {

	cache := &Cache{
		cacheMap: make(map[string]cacheEntry),
		duration: duration,
	}

	go cache.reapLoop()

	return cache
}

// Create a cache.Add method that adds a new entry to the cache
func (c *Cache) Add(key string, val []byte) {
	c.MU.Lock()
	defer c.MU.Unlock()
	c.cacheMap[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

// Create a cache.Get method that retrieves an entry from the cache
func (c *Cache) Get(key string) ([]byte, bool) {
	c.MU.RLock()
	defer c.MU.RUnlock()
	entry, exists := c.cacheMap[key]
	if !exists {
		return nil, false
	}
	// Check if the entry has expired
	if time.Since(entry.createdAt) > c.duration {

		return nil, false
	}
	return entry.val, true
}

// Create a cache.reapLoop method that is called when the cache is created
func (c *Cache) reapLoop() {
	// remove any entries older than the time duration usiing time.Ticker
	ticker := time.NewTicker(c.duration)
	defer ticker.Stop()
	for range ticker.C {
		c.MU.Lock()
		for key, entry := range c.cacheMap {
			if time.Since(entry.createdAt) > c.duration {
				delete(c.cacheMap, key)
			}
		}
		c.MU.Unlock()
	}

}
