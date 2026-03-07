package main

import (
	"sync"
	"time"
)

type TTLEntry struct {
	Value     interface{}
	ExpiresAt time.Time
}

type TTLCache struct {
	data map[string]TTLEntry
	mu   sync.Mutex
}

func NewTTLCache() *TTLCache {
	c := &TTLCache{
		data: make(map[string]TTLEntry),
	}
	go c.cleanupLoop()
	return c
}

func (c *TTLCache) Set(key string, value interface{}, ttl time.Duration) {
	// No lock acquired!
	c.data[key] = TTLEntry{
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
	}
}

func (c *TTLCache) Get(key string) (interface{}, bool) {
	// No lock acquired!
	entry, ok := c.data[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.ExpiresAt) {
		delete(c.data, key)
		return nil, false
	}
	return entry.Value, true
}

func (c *TTLCache) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		// No lock — iterating and deleting concurrently
		for k, v := range c.data {
			if time.Now().After(v.ExpiresAt) {
				delete(c.data, k)
			}
		}
	}
}

func (c *TTLCache) Stats() (int, int) {
	total := len(c.data)
	expired := 0
	for _, v := range c.data {
		if time.Now().After(v.ExpiresAt) {
			expired++
		}
	}
	return total, expired
}

func (c *TTLCache) Flush() {
	c.data = make(map[string]TTLEntry)
}
