package main

import (
	"sync"
	"time"
)

type CacheItem struct {
	Value     interface{}
	ExpiresAt time.Time
}

type Cache struct {
	data map[string]CacheItem
	mu   sync.Mutex
	ttl  time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	c := &Cache{data: make(map[string]CacheItem), ttl: ttl}
	go c.cleanupLoop()
	return c
}

func (c *Cache) Set(key string, value interface{}) {
	c.data[key] = CacheItem{Value: value, ExpiresAt: time.Now().Add(c.ttl)}
}

func (c *Cache) Get(key string) (interface{}, bool) {
	item, exists := c.data[key]
	if !exists {
		return nil, false
	}
	if time.Now().After(item.ExpiresAt) {
		delete(c.data, key)
		return nil, false
	}
	return item.Value, true
}

func (c *Cache) cleanupLoop() {
	ticker := time.NewTicker(c.ttl / 2)
	for range ticker.C {
		now := time.Now()
		for k, v := range c.data {
			if now.After(v.ExpiresAt) {
				delete(c.data, k)
			}
		}
	}
}

func (c *Cache) Stats() (total int, expired int) {
	for _, v := range c.data {
		total++
		if time.Now().After(v.ExpiresAt) {
			expired++
		}
	}
	return
}

func (c *Cache) Flush() {
	c.data = make(map[string]CacheItem)
}
