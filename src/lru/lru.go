package lru

import (
	"container/list"
	"time"
)

type CacheProvider[T comparable] interface {
	Has(key string) bool
	Get(key string) (T, bool)
	Set(key string, value T)
}

type lruCache[T comparable] struct {
	limit int
	ttl   time.Duration
	ll    *list.List
	cache map[string]*list.Element
}

type entry[T comparable] struct {
	k         string
	v         T
	createdAt time.Time
}

// @TODO: CreateLRUCacheProvider creates a new LRU cache provider and implements the CacheProvider interface
func CreateLRUCacheProvider[T comparable](itemLimit int, ttl time.Duration) CacheProvider[T] {
	if itemLimit <= 0 {
		panic("itemLimit <= 0")
	}

	return &lruCache[T]{
		limit: itemLimit,
		ttl:   ttl,
		ll:    list.New(),
		cache: make(map[string]*list.Element),
	}
}

func (c *lruCache[T]) Has(key string) bool {
	ele, ok := c.cache[key]
	if !ok {
		return false
	}

	ent := ele.Value.(*entry[T])
	if c.ttl > 0 && time.Since(ent.createdAt) > c.ttl {
		return false
	}

	return true
}

func (c *lruCache[T]) Get(key string) (T, bool) {
	ele, ok := c.cache[key]
	if !ok {
		var zero T
		return zero, false
	}

	ent := ele.Value.(*entry[T])
	if c.ttl > 0 && time.Since(ent.createdAt) > c.ttl {
		c.remove(ele)

		var zero T
		return zero, false
	}

	c.ll.MoveToFront(ele)
	return ent.v, true
}

func (c *lruCache[T]) Set(key string, value T) {
	if ele, ok := c.cache[key]; ok {
		ent := ele.Value.(*entry[T])
		ent.v = value
		ent.createdAt = time.Now()
		c.ll.MoveToFront(ele)
		return
	}

	ent := &entry[T]{
		k:         key,
		v:         value,
		createdAt: time.Now(),
	}
	ele := c.ll.PushFront(ent)
	c.cache[key] = ele

	if c.ll.Len() > c.limit {
		ele := c.ll.Back()
		if ele != nil {
			c.remove(ele)
		}
	}
}

func (c *lruCache[T]) remove(e *list.Element) {
	c.ll.Remove(e)
	ent := e.Value.(*entry[T])
	delete(c.cache, ent.k)
}
