package pokecache

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {
	Cache map[string]CacheEntry
	Mu    sync.Mutex
}

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

func (c *Cache) Add(key string, val []byte) {
	c.Mu.Lock()
	c.Cache[key] = CacheEntry{
		CreatedAt: time.Now(),
		Val:       val,
	}
	c.Mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.Mu.Lock()
	defer c.Mu.Unlock()

	if _, ok := c.Cache[key]; ok {
		return c.Cache[key].Val, true
	}
	return []byte{}, false
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.Mu.Lock()
		for key, elem := range c.Cache {
			if time.Now().Sub(elem.CreatedAt) > interval {
				fmt.Sprintf("DELETING %s", key)
				delete(c.Cache, key)
			}
		}
		c.Mu.Unlock()
	}
}

func (c *Cache) reap() {

}

func NewCache(interval time.Duration) *Cache {
	newCache := &Cache{
		Cache: map[string]CacheEntry{},
		Mu:    sync.Mutex{},
	}

	go newCache.reapLoop(interval)

	return newCache
}
