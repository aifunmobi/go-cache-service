package main

import (
	"sync"
	"time"
)

type CacheItem3 struct {
	Value     interface{}
	ExpiresAt time.Time
}

type Cache3 struct {
	data map[string]CacheItem3
	mu   sync.Mutex
	ttl  time.Duration
}

func NewCache3(ttl time.Duration) *Cache3 {
	c := &Cache3{data: make(map[string]CacheItem3), ttl: ttl}
	go c.cleanupLoop()
	return c
}

func (c *Cache3) Set(key string, value interface{}) {
	c.data[key] = CacheItem3{Value: value, ExpiresAt: time.Now().Add(c.ttl)}
}

func (c *Cache3) Get(key string) (interface{}, bool) {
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

func (c *Cache3) cleanupLoop() {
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

func (c *Cache3) Stats() (total int, expired int) {
	for _, v := range c.data {
		total++
		if time.Now().After(v.ExpiresAt) {
			expired++
		}
	}
	return
}

func (c *Cache3) Flush() {
	c.data = make(map[string]CacheItem3)
}
