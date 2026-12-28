package npk

import (
	"container/list"
	"sync"
)

type lruCache[K comparable, V any] struct {
	mu         sync.Mutex
	maxEntries int
	maxCost    int64
	cost       int64
	order      *list.List
	items      map[K]*list.Element
}

type lruItem[K comparable, V any] struct {
	key   K
	value V
	cost  int64
}

func newLRU[K comparable, V any](maxEntries int, maxCost int64) *lruCache[K, V] {
	return &lruCache[K, V]{maxEntries: maxEntries, maxCost: maxCost, order: list.New(), items: map[K]*list.Element{}}
}

func (c *lruCache[K, V]) get(key K) (value V, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return value, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*lruItem[K, V]).value, true
}

func (c *lruCache[K, V]) getOrAdd(key K, value V, cost int64) V {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.order.MoveToFront(el)
		return el.Value.(*lruItem[K, V]).value
	}
	c.items[key] = c.order.PushFront(&lruItem[K, V]{key, value, cost})
	c.cost += cost
	c.evict()
	return value
}

func (c *lruCache[K, V]) remove(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, ok := c.items[key]; ok {
		c.drop(el)
	}
}

func (c *lruCache[K, V]) setMaxEntries(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.maxEntries = max(1, n)
	c.evict()
}

func (c *lruCache[K, V]) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}

func (c *lruCache[K, V]) evict() {
	for n := c.order.Len(); n > 1 && (n > c.maxEntries || c.cost > c.maxCost); n-- {
		c.drop(c.order.Back())
	}
}

func (c *lruCache[K, V]) drop(el *list.Element) {
	item := c.order.Remove(el).(*lruItem[K, V])
	delete(c.items, item.key)
	c.cost -= item.cost
}
