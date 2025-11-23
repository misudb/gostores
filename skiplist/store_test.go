package skiplist

import (
	"testing"
)

func TestNewStringStore(t *testing.T) {
	store := NewStringStore()
	if store == nil {
		t.Fatal("NewStringStore() returned nil")
	}
	if store.Len() != 0 {
		t.Errorf("New store should have length 0, got %d", store.Len())
	}
}

func TestStringStoreSetAndGet(t *testing.T) {
	store := NewStringStore()
	
	key := "testkey"
	value := "testvalue"
	
	err := store.Set(key, value)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	retrieved, exists, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !exists {
		t.Fatal("Key should exist after Set")
	}
	if retrieved != value {
		t.Errorf("Expected value %s, got %s", value, retrieved)
	}
}

func TestStringStoreUpdate(t *testing.T) {
	store := NewStringStore()
	
	key := "key"
	value1 := "value1"
	value2 := "value2"
	
	store.Set(key, value1)
	store.Set(key, value2)
	
	retrieved, exists, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !exists {
		t.Fatal("Key should exist after update")
	}
	if retrieved != value2 {
		t.Errorf("Expected updated value %s, got %s", value2, retrieved)
	}
	
	if store.Len() != 1 {
		t.Errorf("Expected length 1 after update, got %d", store.Len())
	}
}

func TestStringStoreDelete(t *testing.T) {
	store := NewStringStore()
	
	key := "key"
	value := "value"
	
	store.Set(key, value)
	deleted := store.Delete(key)
	
	if !deleted {
		t.Error("Delete should return true for existing key")
	}
	
	_, exists, _ := store.Get(key)
	if exists {
		t.Error("Key should not exist after deletion")
	}
	
	if store.Len() != 0 {
		t.Errorf("Expected length 0 after deletion, got %d", store.Len())
	}
}

func TestStringStoreHas(t *testing.T) {
	store := NewStringStore()
	
	key := "key"
	value := "value"
	
	if store.Has(key) {
		t.Error("Has should return false for nonexistent key")
	}
	
	store.Set(key, value)
	
	if !store.Has(key) {
		t.Error("Has should return true for existing key")
	}
}

func TestStringStoreClear(t *testing.T) {
	store := NewStringStore()
	
	for i := 0; i < 10; i++ {
		store.Set(string(rune('a'+i)), "value")
	}
	
	store.Clear()
	
	if store.Len() != 0 {
		t.Errorf("Length should be 0 after Clear, got %d", store.Len())
	}
}

type TestStruct struct {
	Name  string
	Value int
}

func TestNewJSONStore(t *testing.T) {
	store := NewJSONStore[TestStruct]()
	if store == nil {
		t.Fatal("NewJSONStore() returned nil")
	}
	
	key := "test"
	value := TestStruct{Name: "test", Value: 42}
	
	err := store.Set(key, value)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	retrieved, exists, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !exists {
		t.Fatal("Key should exist after Set")
	}
	if retrieved.Name != value.Name || retrieved.Value != value.Value {
		t.Errorf("Expected value %+v, got %+v", value, retrieved)
	}
}

func TestJSONStoreWithComplexTypes(t *testing.T) {
	type ComplexStruct struct {
		ID       int
		Name     string
		Tags     []string
		Metadata map[string]interface{}
	}
	
	store := NewJSONStore[ComplexStruct]()
	
	key := "complex"
	value := ComplexStruct{
		ID:   1,
		Name: "Test",
		Tags: []string{"tag1", "tag2"},
		Metadata: map[string]interface{}{
			"key1": "value1",
			"key2": 42,
		},
	}
	
	err := store.Set(key, value)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	retrieved, exists, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !exists {
		t.Fatal("Key should exist after Set")
	}
	if retrieved.ID != value.ID || retrieved.Name != value.Name {
		t.Errorf("Expected value %+v, got %+v", value, retrieved)
	}
	if len(retrieved.Tags) != len(value.Tags) {
		t.Errorf("Expected %d tags, got %d", len(value.Tags), len(retrieved.Tags))
	}
}

func TestNewStoreWithCustomSerializers(t *testing.T) {
	// Create a store with int keys and string values
	store := NewStore(
		func(k int) []byte {
			return []byte{byte(k), byte(k >> 8), byte(k >> 16), byte(k >> 24)}
		},
		func(v string) ([]byte, error) { return []byte(v), nil },
		func(b []byte) (string, error) { return string(b), nil },
	)
	
	key := 12345
	value := "test value"
	
	err := store.Set(key, value)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	
	retrieved, exists, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !exists {
		t.Fatal("Key should exist after Set")
	}
	if retrieved != value {
		t.Errorf("Expected value %s, got %s", value, retrieved)
	}
}

func TestStoreGetNonexistent(t *testing.T) {
	store := NewStringStore()
	
	_, exists, err := store.Get("nonexistent")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if exists {
		t.Error("Nonexistent key should not exist")
	}
}

func TestStoreDeleteNonexistent(t *testing.T) {
	store := NewStringStore()
	
	deleted := store.Delete("nonexistent")
	if deleted {
		t.Error("Delete should return false for nonexistent key")
	}
}

func TestMultipleStores(t *testing.T) {
	// Create multiple independent stores
	store1 := NewStringStore()
	store2 := NewStringStore()
	
	store1.Set("key", "value1")
	store2.Set("key", "value2")
	
	val1, exists1, _ := store1.Get("key")
	val2, exists2, _ := store2.Get("key")
	
	if !exists1 || !exists2 {
		t.Fatal("Keys should exist in both stores")
	}
	
	if val1 != "value1" {
		t.Errorf("Store1 should have value1, got %s", val1)
	}
	if val2 != "value2" {
		t.Errorf("Store2 should have value2, got %s", val2)
	}
}
