package skiplist

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

func TestNew(t *testing.T) {
	sl := New()
	if sl == nil {
		t.Fatal("New() returned nil")
	}
	if sl.Len() != 0 {
		t.Errorf("New skiplist should have length 0, got %d", sl.Len())
	}
}

func TestSetAndGet(t *testing.T) {
	sl := New()
	
	key := []byte("testkey")
	value := []byte("testvalue")
	
	sl.Set(key, value)
	
	retrieved, exists := sl.Get(key)
	if !exists {
		t.Fatal("Key should exist after Set")
	}
	if !bytes.Equal(retrieved, value) {
		t.Errorf("Expected value %s, got %s", value, retrieved)
	}
}

func TestGetNonexistent(t *testing.T) {
	sl := New()
	
	_, exists := sl.Get([]byte("nonexistent"))
	if exists {
		t.Error("Nonexistent key should not exist")
	}
}

func TestUpdate(t *testing.T) {
	sl := New()
	
	key := []byte("key")
	value1 := []byte("value1")
	value2 := []byte("value2")
	
	sl.Set(key, value1)
	sl.Set(key, value2)
	
	retrieved, exists := sl.Get(key)
	if !exists {
		t.Fatal("Key should exist after update")
	}
	if !bytes.Equal(retrieved, value2) {
		t.Errorf("Expected updated value %s, got %s", value2, retrieved)
	}
	
	if sl.Len() != 1 {
		t.Errorf("Expected length 1 after update, got %d", sl.Len())
	}
}

func TestDelete(t *testing.T) {
	sl := New()
	
	key := []byte("key")
	value := []byte("value")
	
	sl.Set(key, value)
	deleted := sl.Delete(key)
	
	if !deleted {
		t.Error("Delete should return true for existing key")
	}
	
	_, exists := sl.Get(key)
	if exists {
		t.Error("Key should not exist after deletion")
	}
	
	if sl.Len() != 0 {
		t.Errorf("Expected length 0 after deletion, got %d", sl.Len())
	}
}

func TestDeleteNonexistent(t *testing.T) {
	sl := New()
	
	deleted := sl.Delete([]byte("nonexistent"))
	if deleted {
		t.Error("Delete should return false for nonexistent key")
	}
}

func TestHas(t *testing.T) {
	sl := New()
	
	key := []byte("key")
	value := []byte("value")
	
	if sl.Has(key) {
		t.Error("Has should return false for nonexistent key")
	}
	
	sl.Set(key, value)
	
	if !sl.Has(key) {
		t.Error("Has should return true for existing key")
	}
}

func TestLen(t *testing.T) {
	sl := New()
	
	if sl.Len() != 0 {
		t.Errorf("Initial length should be 0, got %d", sl.Len())
	}
	
	for i := 0; i < 10; i++ {
		sl.Set([]byte(fmt.Sprintf("key%d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	if sl.Len() != 10 {
		t.Errorf("Expected length 10, got %d", sl.Len())
	}
	
	sl.Delete([]byte("key5"))
	
	if sl.Len() != 9 {
		t.Errorf("Expected length 9 after deletion, got %d", sl.Len())
	}
}

func TestClear(t *testing.T) {
	sl := New()
	
	for i := 0; i < 10; i++ {
		sl.Set([]byte(fmt.Sprintf("key%d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	sl.Clear()
	
	if sl.Len() != 0 {
		t.Errorf("Length should be 0 after Clear, got %d", sl.Len())
	}
	
	_, exists := sl.Get([]byte("key0"))
	if exists {
		t.Error("Keys should not exist after Clear")
	}
}

func TestRange(t *testing.T) {
	sl := New()
	
	testData := map[string]string{
		"apple":  "red",
		"banana": "yellow",
		"cherry": "red",
		"date":   "brown",
	}
	
	for k, v := range testData {
		sl.Set([]byte(k), []byte(v))
	}
	
	// Collect all keys in order
	var keys []string
	sl.Range(func(key, value []byte) bool {
		keys = append(keys, string(key))
		return true
	})
	
	// Keys should be in lexicographic order
	expectedOrder := []string{"apple", "banana", "cherry", "date"}
	if len(keys) != len(expectedOrder) {
		t.Fatalf("Expected %d keys, got %d", len(expectedOrder), len(keys))
	}
	
	for i, key := range keys {
		if key != expectedOrder[i] {
			t.Errorf("Expected key %s at position %d, got %s", expectedOrder[i], i, key)
		}
	}
}

func TestRangeEarlyStop(t *testing.T) {
	sl := New()
	
	for i := 0; i < 10; i++ {
		sl.Set([]byte(fmt.Sprintf("key%02d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	count := 0
	sl.Range(func(key, value []byte) bool {
		count++
		return count < 5
	})
	
	if count != 5 {
		t.Errorf("Expected to visit 5 items, visited %d", count)
	}
}

func TestMultipleOperations(t *testing.T) {
	sl := New()
	
	// Insert multiple items
	for i := 0; i < 100; i++ {
		sl.Set([]byte(fmt.Sprintf("key%03d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	if sl.Len() != 100 {
		t.Errorf("Expected length 100, got %d", sl.Len())
	}
	
	// Verify all items exist
	for i := 0; i < 100; i++ {
		key := []byte(fmt.Sprintf("key%03d", i))
		value := []byte(fmt.Sprintf("value%d", i))
		
		retrieved, exists := sl.Get(key)
		if !exists {
			t.Errorf("Key %s should exist", key)
		}
		if !bytes.Equal(retrieved, value) {
			t.Errorf("Expected value %s, got %s", value, retrieved)
		}
	}
	
	// Delete every other item
	for i := 0; i < 100; i += 2 {
		sl.Delete([]byte(fmt.Sprintf("key%03d", i)))
	}
	
	if sl.Len() != 50 {
		t.Errorf("Expected length 50 after deletions, got %d", sl.Len())
	}
	
	// Verify deleted items don't exist
	for i := 0; i < 100; i += 2 {
		_, exists := sl.Get([]byte(fmt.Sprintf("key%03d", i)))
		if exists {
			t.Errorf("Key key%03d should not exist", i)
		}
	}
	
	// Verify remaining items still exist
	for i := 1; i < 100; i += 2 {
		_, exists := sl.Get([]byte(fmt.Sprintf("key%03d", i)))
		if !exists {
			t.Errorf("Key key%03d should exist", i)
		}
	}
}

func TestCompareKeys(t *testing.T) {
	tests := []struct {
		a        []byte
		b        []byte
		expected int
	}{
		{[]byte("a"), []byte("b"), -1},
		{[]byte("b"), []byte("a"), 1},
		{[]byte("a"), []byte("a"), 0},
		{[]byte(""), []byte("a"), -1},
		{[]byte("a"), []byte(""), 1},
		{[]byte("abc"), []byte("abd"), -1},
	}
	
	for _, tt := range tests {
		result := compareKeys(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("compareKeys(%s, %s) = %d, expected %d", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestConcurrency(t *testing.T) {
	sl := New()
	done := make(chan bool)
	
	// Multiple goroutines writing
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				key := []byte(fmt.Sprintf("key%d-%d", id, j))
				value := []byte(fmt.Sprintf("value%d-%d", id, j))
				sl.Set(key, value)
			}
			done <- true
		}(i)
	}
	
	// Multiple goroutines reading
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				key := []byte(fmt.Sprintf("key%d-%d", id, j))
				sl.Get(key)
			}
			done <- true
		}(i)
	}
	
	// Wait for all goroutines
	for i := 0; i < 20; i++ {
		<-done
	}
	
	// Verify data integrity
	if sl.Len() != 1000 {
		t.Errorf("Expected length 1000, got %d", sl.Len())
	}
}

func TestRandomOperations(t *testing.T) {
	sl := New()
	r := rand.New(rand.NewSource(42))
	
	operations := 1000
	keys := make([][]byte, 0)
	
	for i := 0; i < operations; i++ {
		op := r.Intn(3)
		
		switch op {
		case 0: // Set
			key := []byte(fmt.Sprintf("key%d", r.Intn(100)))
			value := []byte(fmt.Sprintf("value%d", r.Intn(100)))
			sl.Set(key, value)
			keys = append(keys, key)
			
		case 1: // Get
			if len(keys) > 0 {
				key := keys[r.Intn(len(keys))]
				sl.Get(key)
			}
			
		case 2: // Delete
			if len(keys) > 0 {
				idx := r.Intn(len(keys))
				sl.Delete(keys[idx])
			}
		}
	}
	
	// Just verify the skiplist is still functional
	sl.Set([]byte("finalkey"), []byte("finalvalue"))
	value, exists := sl.Get([]byte("finalkey"))
	if !exists || !bytes.Equal(value, []byte("finalvalue")) {
		t.Error("Skiplist should still be functional after random operations")
	}
}
