// Package skiplist provides a skiplist-based key-value store implementation.
// It supports both generic typed keys and byte-based keys for maximum flexibility and efficiency.
package skiplist

import (
	"bytes"
	"math/rand"
	"sync"
)

const (
	// MaxLevel is the maximum level for skiplist nodes
	MaxLevel = 32
	// Probability is the probability factor for level generation
	Probability = 0.25
)

// node represents a node in the skiplist
type node struct {
	key     []byte
	value   []byte
	forward []*node
}

// SkipList is a skiplist-based key-value store
type SkipList struct {
	head     *node
	level    int
	length   int
	mu       sync.RWMutex
	randSrc  *rand.Rand
}

// New creates a new SkipList
func New() *SkipList {
	head := &node{
		forward: make([]*node, MaxLevel),
	}
	return &SkipList{
		head:    head,
		level:   0,
		length:  0,
		randSrc: rand.New(rand.NewSource(rand.Int63())),
	}
}

// randomLevel generates a random level for a new node
func (sl *SkipList) randomLevel() int {
	level := 0
	for level < MaxLevel-1 && sl.randSrc.Float64() < Probability {
		level++
	}
	return level
}

// compareKeys compares two byte slices lexicographically
// Returns: -1 if a < b, 0 if a == b, 1 if a > b
func compareKeys(a, b []byte) int {
	return bytes.Compare(a, b)
}

// Set inserts or updates a key-value pair in the skiplist
func (sl *SkipList) Set(key, value []byte) {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*node, MaxLevel)
	current := sl.head

	// Find the position to insert
	for i := sl.level; i >= 0; i-- {
		for current.forward[i] != nil && compareKeys(current.forward[i].key, key) < 0 {
			current = current.forward[i]
		}
		update[i] = current
	}

	current = current.forward[0]

	// If key exists, update value
	if current != nil && compareKeys(current.key, key) == 0 {
		current.value = value
		return
	}

	// Insert new node
	newLevel := sl.randomLevel()
	if newLevel > sl.level {
		for i := sl.level + 1; i <= newLevel; i++ {
			update[i] = sl.head
		}
		sl.level = newLevel
	}

	newNode := &node{
		key:     key,
		value:   value,
		forward: make([]*node, newLevel+1),
	}

	for i := 0; i <= newLevel; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}

	sl.length++
}

// Get retrieves the value associated with a key
func (sl *SkipList) Get(key []byte) ([]byte, bool) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	current := sl.head

	// Search for the key
	for i := sl.level; i >= 0; i-- {
		for current.forward[i] != nil && compareKeys(current.forward[i].key, key) < 0 {
			current = current.forward[i]
		}
	}

	current = current.forward[0]

	if current != nil && compareKeys(current.key, key) == 0 {
		return current.value, true
	}

	return nil, false
}

// Delete removes a key-value pair from the skiplist
func (sl *SkipList) Delete(key []byte) bool {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	update := make([]*node, MaxLevel)
	current := sl.head

	// Find the node to delete
	for i := sl.level; i >= 0; i-- {
		for current.forward[i] != nil && compareKeys(current.forward[i].key, key) < 0 {
			current = current.forward[i]
		}
		update[i] = current
	}

	current = current.forward[0]

	if current == nil || compareKeys(current.key, key) != 0 {
		return false
	}

	// Remove the node
	for i := 0; i <= sl.level; i++ {
		if update[i].forward[i] != current {
			break
		}
		update[i].forward[i] = current.forward[i]
	}

	// Update level
	for sl.level > 0 && sl.head.forward[sl.level] == nil {
		sl.level--
	}

	sl.length--
	return true
}

// Len returns the number of key-value pairs in the skiplist
func (sl *SkipList) Len() int {
	sl.mu.RLock()
	defer sl.mu.RUnlock()
	return sl.length
}

// Clear removes all key-value pairs from the skiplist
func (sl *SkipList) Clear() {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	sl.head = &node{
		forward: make([]*node, MaxLevel),
	}
	sl.level = 0
	sl.length = 0
}

// Range iterates over all key-value pairs in ascending key order
// The iteration stops if the function returns false
func (sl *SkipList) Range(fn func(key, value []byte) bool) {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	current := sl.head.forward[0]
	for current != nil {
		if !fn(current.key, current.value) {
			break
		}
		current = current.forward[0]
	}
}

// Has checks if a key exists in the skiplist
func (sl *SkipList) Has(key []byte) bool {
	_, exists := sl.Get(key)
	return exists
}
