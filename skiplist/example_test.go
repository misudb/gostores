package skiplist_test

import (
	"fmt"
	"github.com/misudb/gostores/skiplist"
)

// Example of using the basic SkipList with byte keys and values
func ExampleSkipList() {
	// Create a new skiplist
	sl := skiplist.New()
	
	// Set some key-value pairs
	sl.Set([]byte("apple"), []byte("red"))
	sl.Set([]byte("banana"), []byte("yellow"))
	sl.Set([]byte("cherry"), []byte("red"))
	
	// Get a value
	if value, exists := sl.Get([]byte("banana")); exists {
		fmt.Printf("banana is %s\n", value)
	}
	
	// Check if a key exists
	if sl.Has([]byte("apple")) {
		fmt.Println("apple exists")
	}
	
	// Get the number of items
	fmt.Printf("Length: %d\n", sl.Len())
	
	// Iterate over all items in order
	fmt.Println("All items:")
	sl.Range(func(key, value []byte) bool {
		fmt.Printf("  %s: %s\n", key, value)
		return true
	})
	
	// Delete an item
	sl.Delete([]byte("banana"))
	fmt.Printf("After delete, length: %d\n", sl.Len())
	
	// Output:
	// banana is yellow
	// apple exists
	// Length: 3
	// All items:
	//   apple: red
	//   banana: yellow
	//   cherry: red
	// After delete, length: 2
}

// Example of using a string-based store
func ExampleNewStringStore() {
	// Create a string store
	store := skiplist.NewStringStore()
	
	// Set values
	store.Set("name", "Alice")
	store.Set("city", "New York")
	store.Set("country", "USA")
	
	// Get a value
	if value, exists, err := store.Get("name"); err == nil && exists {
		fmt.Printf("Name: %s\n", value)
	}
	
	// Check length
	fmt.Printf("Store has %d items\n", store.Len())
	
	// Output:
	// Name: Alice
	// Store has 3 items
}

// Example of using a JSON store with custom structs
func ExampleNewJSONStore() {
	type User struct {
		Name  string
		Age   int
		Email string
	}
	
	// Create a JSON store for User structs
	store := skiplist.NewJSONStore[User]()
	
	// Set values
	store.Set("user1", User{Name: "Alice", Age: 30, Email: "alice@example.com"})
	store.Set("user2", User{Name: "Bob", Age: 25, Email: "bob@example.com"})
	
	// Get a value
	if user, exists, err := store.Get("user1"); err == nil && exists {
		fmt.Printf("User: %s, Age: %d\n", user.Name, user.Age)
	}
	
	// Update a value
	store.Set("user1", User{Name: "Alice", Age: 31, Email: "alice@example.com"})
	
	if user, exists, err := store.Get("user1"); err == nil && exists {
		fmt.Printf("Updated User: %s, Age: %d\n", user.Name, user.Age)
	}
	
	// Output:
	// User: Alice, Age: 30
	// Updated User: Alice, Age: 31
}

// Example of using a custom store with custom serialization
func ExampleNewStore() {
	// Create a store with int keys and string values
	store := skiplist.NewStore(
		// Key serializer (int to bytes)
		func(k int) []byte {
			return []byte(fmt.Sprintf("%010d", k))
		},
		// Value serializer (string to bytes)
		func(v string) ([]byte, error) {
			return []byte(v), nil
		},
		// Value deserializer (bytes to string)
		func(b []byte) (string, error) {
			return string(b), nil
		},
	)
	
	// Set values with integer keys
	store.Set(1, "one")
	store.Set(100, "one hundred")
	store.Set(42, "forty-two")
	
	// Get a value
	if value, exists, err := store.Get(42); err == nil && exists {
		fmt.Printf("42 = %s\n", value)
	}
	
	fmt.Printf("Store has %d items\n", store.Len())
	
	// Output:
	// 42 = forty-two
	// Store has 3 items
}

// Example demonstrating ordered iteration
func ExampleSkipList_Range() {
	sl := skiplist.New()
	
	// Insert items in random order
	sl.Set([]byte("dog"), []byte("woof"))
	sl.Set([]byte("cat"), []byte("meow"))
	sl.Set([]byte("bird"), []byte("chirp"))
	sl.Set([]byte("elephant"), []byte("trumpet"))
	
	// Items are returned in lexicographic order
	fmt.Println("Animals in order:")
	sl.Range(func(key, value []byte) bool {
		fmt.Printf("%s says %s\n", key, value)
		return true
	})
	
	// Output:
	// Animals in order:
	// bird says chirp
	// cat says meow
	// dog says woof
	// elephant says trumpet
}

// Example of early termination in Range
func ExampleSkipList_Range_earlyStop() {
	sl := skiplist.New()
	
	for i := 1; i <= 10; i++ {
		sl.Set([]byte(fmt.Sprintf("%02d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	// Only process first 3 items
	count := 0
	fmt.Println("First 3 items:")
	sl.Range(func(key, value []byte) bool {
		fmt.Printf("%s: %s\n", key, value)
		count++
		return count < 3
	})
	
	// Output:
	// First 3 items:
	// 01: value1
	// 02: value2
	// 03: value3
}
