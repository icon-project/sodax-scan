package main

import (
	"sync"
	"time"
)

type countEntry struct {
	done      chan struct{}
	rows      []Row
	err       error
	expiresAt time.Time
}

type countCache struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxEntries int
	entries    map[string]*countEntry
	order      []string
}

func newCountCache(ttl time.Duration, maxEntries int) *countCache {
	return &countCache{ttl: ttl, maxEntries: maxEntries, entries: map[string]*countEntry{}}
}

func (c *countCache) get(key string, load func() ([]Row, error)) ([]Row, error) {
	c.mu.Lock()
	if e, ok := c.entries[key]; ok && time.Now().Before(e.expiresAt) {
		c.mu.Unlock()
		<-e.done
		return e.rows, e.err
	}
	if len(c.entries) >= c.maxEntries {
		c.evictLocked()
	}
	e := &countEntry{done: make(chan struct{}), expiresAt: time.Now().Add(c.ttl)}
	if _, exists := c.entries[key]; !exists {
		c.order = append(c.order, key)
	}
	c.entries[key] = e
	c.mu.Unlock()

	e.rows, e.err = load()
	close(e.done)
	if e.err != nil {
		c.mu.Lock()
		if c.entries[key] == e {
			delete(c.entries, key)
		}
		c.mu.Unlock()
	}
	return e.rows, e.err
}

func (c *countCache) evictLocked() {
	now := time.Now()
	kept := c.order[:0]
	for _, k := range c.order {
		e, ok := c.entries[k]
		if !ok {
			continue
		}
		if !now.Before(e.expiresAt) {
			delete(c.entries, k)
			continue
		}
		kept = append(kept, k)
	}
	c.order = kept
	for len(c.entries) >= c.maxEntries && len(c.order) > 0 {
		delete(c.entries, c.order[0])
		c.order = c.order[1:]
	}
}
