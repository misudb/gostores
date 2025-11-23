# Skiplist Key-Value Store

A high-performance, thread-safe key-value store implementation using skiplist data structure in Go.

## Features

- **Efficient Operations**: Average O(log n) time complexity for insertion, deletion, and lookup
- **Thread-Safe**: Built-in mutex protection for concurrent access
- **Flexible Key-Value Types**: 
  - Byte-based interface for maximum efficiency
  - Generic typed interface for type safety
  - Built-in support for string and JSON serialization
- **Ordered Iteration**: Keys are maintained in lexicographic order
- **Zero Dependencies**: Pure Go implementation with no external dependencies

## Installation

```bash
go get github.com/misudb/gostores/skiplist
```

## Quick Start

### Using the Byte-Based Interface (Most Efficient)

```go
import "github.com/misudb/gostores/skiplist"

// Create a new skiplist
sl := skiplist.New()

// Set key-value pairs
sl.Set([]byte("key1"), []byte("value1"))
sl.Set([]byte("key2"), []byte("value2"))

// Get a value
if value, exists := sl.Get([]byte("key1")); exists {
    fmt.Printf("Found: %s\n", value)
}

// Delete a key
sl.Delete([]byte("key1"))

// Iterate over all entries
sl.Range(func(key, value []byte) bool {
    fmt.Printf("%s: %s\n", key, value)
    return true // continue iteration
})
```

### Using the String Store

```go
// Create a string store
store := skiplist.NewStringStore()

// Use string keys and values directly
store.Set("username", "alice")
store.Set("email", "alice@example.com")

if value, exists, err := store.Get("username"); err == nil && exists {
    fmt.Printf("Username: %s\n", value)
}
```

### Using the JSON Store

```go
type User struct {
    Name  string
    Age   int
    Email string
}

// Create a JSON store
store := skiplist.NewJSONStore[User]()

// Store complex objects
user := User{Name: "Alice", Age: 30, Email: "alice@example.com"}
store.Set("user:1", user)

if retrieved, exists, err := store.Get("user:1"); err == nil && exists {
    fmt.Printf("User: %+v\n", retrieved)
}
```

## API Reference

### SkipList (Byte-Based Interface)

#### `New() *SkipList`
Creates a new skiplist instance.

#### `Set(key, value []byte)`
Inserts or updates a key-value pair.

#### `Get(key []byte) ([]byte, bool)`
Retrieves a value by key. Returns the value and a boolean indicating if the key exists.

#### `Delete(key []byte) bool`
Removes a key-value pair. Returns true if the key existed.

#### `Has(key []byte) bool`
Checks if a key exists in the skiplist.

#### `Len() int`
Returns the number of key-value pairs.

#### `Clear()`
Removes all key-value pairs.

#### `Range(fn func(key, value []byte) bool)`
Iterates over all key-value pairs in ascending order. Iteration stops if the function returns false.

### Store[K, V] (Generic Interface)

#### `NewStringStore() *Store[string, string]`
Creates a store with string keys and values.

#### `NewJSONStore[V any]() *Store[string, V]`
Creates a store with string keys and JSON-serializable values.

#### `NewStore[K, V](keyToBytes, valueToBytes, bytesToValue) *Store[K, V]`
Creates a store with custom serialization functions.

#### `Set(key K, value V) error`
Stores a key-value pair.

#### `Get(key K) (V, bool, error)`
Retrieves a value by key.

#### `Delete(key K) bool`
Removes a key-value pair.

#### `Has(key K) bool`
Checks if a key exists.

#### `Len() int`
Returns the number of entries.

#### `Clear()`
Removes all entries.

## Performance

The skiplist provides excellent performance characteristics:

- **Average Case**: O(log n) for all operations
- **Space Complexity**: O(n)
- **Ordered Iteration**: Keys are maintained in sorted order without additional cost

Run benchmarks:
```bash
go test -bench=. ./skiplist
```

## Thread Safety

All operations are thread-safe. The implementation uses read-write mutexes for optimal concurrent read performance while ensuring write safety.

## Design Decisions

### Why Byte-Based Keys?

The core implementation uses `[]byte` for keys because:
1. **Efficiency**: No serialization overhead for binary data
2. **Flexibility**: Any data type can be converted to bytes
3. **Comparison**: Direct lexicographic comparison is fast and unambiguous

### Generic Wrapper

The generic `Store[K, V]` wrapper provides type safety and convenience while maintaining the efficiency of the underlying byte-based implementation.

### Skiplist Algorithm

Skiplists provide a probabilistic alternative to balanced trees with simpler implementation and comparable performance. Key characteristics:

- Multiple forward pointers per node (levels)
- Probabilistic balancing (no rotations needed)
- Expected O(log n) performance
- Simple and maintainable code

## Examples

See the [example_test.go](example_test.go) file for comprehensive usage examples.

## License

See LICENSE file in the root directory.

## Contributing

Contributions are welcome! Please ensure all tests pass and add new tests for any new functionality.

```bash
# Run tests
go test ./skiplist

# Run tests with coverage
go test -cover ./skiplist

# Run benchmarks
go test -bench=. ./skiplist
```
