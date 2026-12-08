// Package lrucache implements a thread-safe Least Recently Used (LRU) cache.
//
// Design:
//   - Hash map (map[string]*node) for O(1) key lookups.
//   - Doubly linked list with sentinel head/tail nodes for O(1) insertion,
//     removal, and recency promotion without nil-pointer edge cases.
//   - sync.Mutex synchronization for safe concurrent access.
package lrucache

import (
	"errors"
	"sync"
)

// ErrInvalidCapacity is returned when constructing a cache with capacity <= 0.
var ErrInvalidCapacity = errors.New("lrucache: capacity must be greater than zero")

// node represents an entry in the doubly linked list.
type node struct {
	key   string
	value any
	prev  *node
	next  *node
}

// LRUCache is a fixed-capacity, thread-safe Least Recently Used cache.
type LRUCache struct {
	mu       sync.Mutex
	capacity int
	items    map[string]*node
	head     *node // Sentinel node; head.next is the most recently used entry.
	tail     *node // Sentinel node; tail.prev is the least recently used entry.
}

// New creates an LRUCache with the specified positive capacity.
//
// Time Complexity: O(1), Space Complexity: O(capacity)
func New(capacity int) (*LRUCache, error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	head := &node{}
	tail := &node{}
	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		items:    make(map[string]*node, capacity),
		head:     head,
		tail:     tail,
	}, nil
}

// Get retrieves the value associated with key and marks it as most recently used.
// Returns nil and false if the key is not present.
//
// Time Complexity: O(1), Space Complexity: O(1)
func (c *LRUCache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	n, ok := c.items[key]
	if !ok {
		return nil, false
	}

	c.moveToFront(n)
	return n.value, true
}

// Peek retrieves the value associated with key without updating its recency order.
// Returns nil and false if the key is not present.
//
// Time Complexity: O(1), Space Complexity: O(1)
func (c *LRUCache) Peek(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	n, ok := c.items[key]
	if !ok {
		return nil, false
	}

	return n.value, true
}

// Put inserts or updates a key-value pair and marks it as most recently used.
// If the cache is at capacity, the least recently used entry is evicted first.
//
// Time Complexity: O(1), Space Complexity: O(1)
func (c *LRUCache) Put(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if n, ok := c.items[key]; ok {
		n.value = value
		c.moveToFront(n)
		return
	}

	if len(c.items) >= c.capacity {
		c.evictLRU()
	}

	n := &node{key: key, value: value}
	c.items[key] = n
	c.addToFront(n)
}

// Delete removes the entry for key if present, returning whether it existed.
//
// Time Complexity: O(1), Space Complexity: O(1)
func (c *LRUCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	n, ok := c.items[key]
	if !ok {
		return false
	}

	c.removeNode(n)
	delete(c.items, key)
	return true
}

// Len returns the current number of entries stored in the cache.
func (c *LRUCache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// Capacity returns the maximum number of entries the cache can hold.
func (c *LRUCache) Capacity() int {
	return c.capacity
}

// Keys returns all keys ordered from most recently used to least recently used.
//
// Time Complexity: O(n), Space Complexity: O(n)
func (c *LRUCache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	keys := make([]string, 0, len(c.items))
	for curr := c.head.next; curr != c.tail; curr = curr.next {
		keys = append(keys, curr.key)
	}
	return keys
}

// Clear removes all entries from the cache.
//
// Time Complexity: O(1), Space Complexity: O(capacity)
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*node, c.capacity)
	c.head.next = c.tail
	c.tail.prev = c.head
}

func (c *LRUCache) addToFront(n *node) {
	n.prev = c.head
	n.next = c.head.next
	c.head.next.prev = n
	c.head.next = n
}

func (c *LRUCache) removeNode(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
}

func (c *LRUCache) moveToFront(n *node) {
	c.removeNode(n)
	c.addToFront(n)
}

func (c *LRUCache) evictLRU() {
	lru := c.tail.prev
	if lru == c.head {
		return
	}
	c.removeNode(lru)
	delete(c.items, lru.key)
}
