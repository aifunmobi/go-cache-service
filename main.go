package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

type CacheEntry struct {
	Value     interface{}
	ExpiresAt time.Time
}

type Cache struct {
	data map[string]CacheEntry
	mu   sync.Mutex
}

var cache = &Cache{
	data: make(map[string]CacheEntry),
}

func (c *Cache) Get(key string) (interface{}, bool) {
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

func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	c.data[key] = CacheEntry{
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
	}
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

func handleGet(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "key required", 400)
		return
	}

	val, ok := cache.Get(key)
	if !ok {
		http.Error(w, "not found", 404)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"key": key, "value": val})
}

func handleSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
		TTL   int         `json:"ttl"`
	}

	json.NewDecoder(r.Body).Decode(&body)

	ttl := time.Duration(body.TTL) * time.Second
	if ttl == 0 {
		ttl = 5 * time.Minute
	}

	cache.Set(body.Key, body.Value, ttl)
	w.WriteHeader(200)
	fmt.Fprintf(w, "OK")
}

func handleFlush(w http.ResponseWriter, r *http.Request) {
	cache.data = make(map[string]CacheEntry)
	fmt.Fprintf(w, "flushed")
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]int{"entries": len(cache.data)}
	json.NewEncoder(w).Encode(stats)
}

func cleanup() {
	for {
		time.Sleep(30 * time.Second)
		now := time.Now()
		for k, v := range cache.data {
			if now.After(v.ExpiresAt) {
				delete(cache.data, k)
			}
		}
	}
}

func main() {
	go cleanup()

	http.HandleFunc("/get", handleGet)
	http.HandleFunc("/set", handleSet)
	http.HandleFunc("/flush", handleFlush)
	http.HandleFunc("/stats", handleStats)

	log.Println("Cache service running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
// Opus 4.6 test
// Opus 4.6 comparison
