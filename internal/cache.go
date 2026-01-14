package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cache    map[string]cacheEntry
	mu       *sync.Mutex
	interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		cache:    make(map[string]cacheEntry),
		mu:       &sync.Mutex{},
		interval: interval,
	}

	c.reapLoop(interval)
	return c
}

func (ca *Cache) Add(key string, val []byte) {
	ca.cache[key] = cacheEntry{
		val:       val,
		createdAt: time.Now(),
	}
}

func (ca Cache) Get(key string) ([]byte, bool) {
	if cacheItem, ok := ca.cache[key]; ok {
		return cacheItem.val, ok
	} else {
		return nil, false
	}
}

func (ca *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)

	go func() {
		for _ = range ticker.C {
			for k, v := range ca.cache {
				if time.Since(v.createdAt) > interval {
					delete(ca.cache, k)
				}
			}
		}
	}()
}
