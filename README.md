# gostores

Storage Algorithm implementations in Golang

## Overview

This repository provides high-performance data structure implementations for various storage and retrieval algorithms in Go.

## Available Implementations

### Skiplist-based Key-Value Store

A thread-safe, efficient key-value store using skiplist data structure.

**Features:**
- O(log n) average time complexity for insertion, deletion, and lookup
- Thread-safe with read-write mutex protection
- Flexible interfaces: byte-based (most efficient) and generic typed
- Ordered key iteration
- Zero external dependencies

**Quick Example:**

```go
import "github.com/misudb/gostores/skiplist"

// Byte-based interface (most efficient)
sl := skiplist.New()
sl.Set([]byte("key"), []byte("value"))
value, exists := sl.Get([]byte("key"))

// String store
store := skiplist.NewStringStore()
store.Set("key", "value")
value, exists, err := store.Get("key")

// JSON store for complex types
type User struct {
    Name string
    Age  int
}
store := skiplist.NewJSONStore[User]()
store.Set("user1", User{Name: "Alice", Age: 30})
```

See [skiplist/README.md](skiplist/README.md) for detailed documentation.

## Installation

```bash
go get github.com/misudb/gostores
```

## Testing

Run all tests:
```bash
go test ./...
```

Run with coverage:
```bash
go test -cover ./...
```

Run benchmarks:
```bash
go test -bench=. ./...
```

## License

See [LICENSE](LICENSE) file for details.
