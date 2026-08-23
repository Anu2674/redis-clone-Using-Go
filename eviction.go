package main

import (
	"sync"
)

// Node represents a key-value pair in the LRU cache
// Doubly-linked list node for efficient reordering
type Node struct {
	Key   string
	Value string
	Prev  *Node
	Next  *Node
}

// LRUEviction is a Least Recently Used cache with O(1) operations
// Uses HashMap for O(1) lookup and doubly-linked list for O(1) reordering
//
// Architecture:
// - HashMap: key → Node pointer (O(1) lookup)
// - Doubly-Linked List: orders nodes by recency (O(1) move/remove)
//
// Order in list:
// Head ← → [Most Recent] ← → ... ← → [Least Recent] ← → Tail
type LRUEviction struct {
	mu       sync.RWMutex       // Thread-safe access
	cache    map[string]*Node   // HashMap: key → node pointer
	head     *Node              // Most recently used (sentinel)
	tail     *Node              // Least recently used (sentinel)
	capacity int                // Maximum number of keys
	size     int                // Current number of keys
}

// NewLRUEviction creates a new LRU cache with given capacity
func NewLRUEviction(capacity int) *LRUEviction {
	lru := &LRUEviction{
		cache:    make(map[string]*Node),
		capacity: capacity,
		size:     0,
	}

	// Create sentinel nodes for head and tail
	lru.head = &Node{Key: "HEAD"}
	lru.tail = &Node{Key: "TAIL"}

	// Connect sentinels
	lru.head.Next = lru.tail
	lru.tail.Prev = lru.head

	return lru
}

// Get retrieves a value and marks it as recently used
// Moves the node to the front (most recent position)
// Time complexity: O(1)
func (lru *LRUEviction) Get(key string) (string, bool) {
	lru.mu.Lock()
	defer lru.mu.Unlock()

	node, ok := lru.cache[key]
	if !ok {
		return "", false
	}

	// Move to front (most recently used)
	lru.moveToFront(node)

	return node.Value, true
}

// Put stores a key-value pair
// If key exists, update and move to front
// If cache is full, evict least recently used
// Time complexity: O(1)
func (lru *LRUEviction) Put(key, value string) {
	lru.mu.Lock()
	defer lru.mu.Unlock()

	// If key already exists, update it
	if node, ok := lru.cache[key]; ok {
		node.Value = value
		lru.moveToFront(node)
		return
	}

	// Create new node
	newNode := &Node{Key: key, Value: value}
	lru.cache[key] = newNode

	// Add to front (most recently used)
	lru.addToFront(newNode)
	lru.size++

	// If over capacity, evict least recently used
	if lru.size > lru.capacity {
		lru.evictLRU()
	}
}

// Delete removes a key from the cache
func (lru *LRUEviction) Delete(key string) bool {
	lru.mu.Lock()
	defer lru.mu.Unlock()

	node, ok := lru.cache[key]
	if !ok {
		return false
	}

	// Remove from linked list
	lru.removeNode(node)
	delete(lru.cache, key)
	lru.size--

	return true
}

// moveToFront moves a node to the front of the linked list (most recent)
// Time complexity: O(1) because it's just pointer manipulation
func (lru *LRUEviction) moveToFront(node *Node) {
	// Remove from current position
	lru.removeNode(node)

	// Add to front
	lru.addToFront(node)
}

// addToFront adds a node to the front of the list (after head sentinel)
// This position represents "most recently used"
func (lru *LRUEviction) addToFront(node *Node) {
	// Connect node to head's next
	node.Prev = lru.head
	node.Next = lru.head.Next

	// Update neighbors
	lru.head.Next.Prev = node
	lru.head.Next = node
}

// removeNode removes a node from its current position in the list
func (lru *LRUEviction) removeNode(node *Node) {
	prevNode := node.Prev
	nextNode := node.Next

	prevNode.Next = nextNode
	nextNode.Prev = prevNode
}

// evictLRU removes the least recently used node (from tail)
// Time complexity: O(1)
func (lru *LRUEviction) evictLRU() {
	// Get the node right before tail (least recently used)
	lruNode := lru.tail.Prev

	// Don't evict sentinel nodes
	if lruNode == lru.head {
		return
	}

	// Remove from list
	lru.removeNode(lruNode)

	// Remove from hashmap
	delete(lru.cache, lruNode.Key)
	lru.size--
}

// Size returns the current number of keys in the cache
func (lru *LRUEviction) Size() int {
	lru.mu.RLock()
	defer lru.mu.RUnlock()
	return lru.size
}

// Clear removes all keys from the cache
func (lru *LRUEviction) Clear() {
	lru.mu.Lock()
	defer lru.mu.Unlock()

	lru.cache = make(map[string]*Node)
	lru.head.Next = lru.tail
	lru.tail.Prev = lru.head
	lru.size = 0
}
