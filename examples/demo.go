// Example program demonstrating the skiplist-based key-value store
package main

import (
	"fmt"
	"github.com/misudb/gostores/skiplist"
)

func main() {
	fmt.Println("=== Skiplist Key-Value Store Demo ===")
	fmt.Println()

	// Demo 1: Byte-based skiplist
	demo1BasicSkiplist()

	// Demo 2: String store
	demo2StringStore()

	// Demo 3: JSON store
	demo3JSONStore()

	// Demo 4: Ordered iteration
	demo4OrderedIteration()
}

func demo1BasicSkiplist() {
	fmt.Println("Demo 1: Basic Byte-Based Skiplist")
	fmt.Println("----------------------------------")

	sl := skiplist.New()

	// Insert key-value pairs
	sl.Set([]byte("name"), []byte("Alice"))
	sl.Set([]byte("age"), []byte("30"))
	sl.Set([]byte("city"), []byte("New York"))

	// Retrieve values
	if value, exists := sl.Get([]byte("name")); exists {
		fmt.Printf("Name: %s\n", value)
	}

	// Check existence
	fmt.Printf("Has 'age': %v\n", sl.Has([]byte("age")))
	fmt.Printf("Length: %d\n", sl.Len())

	// Delete a key
	sl.Delete([]byte("age"))
	fmt.Printf("After deleting 'age', length: %d\n", sl.Len())

	fmt.Println()
}

func demo2StringStore() {
	fmt.Println("Demo 2: String Store")
	fmt.Println("--------------------")

	store := skiplist.NewStringStore()

	// Store string values
	store.Set("language", "Go")
	store.Set("version", "1.24")
	store.Set("project", "gostores")

	// Retrieve values
	if value, exists, err := store.Get("language"); err == nil && exists {
		fmt.Printf("Language: %s\n", value)
	}

	if value, exists, err := store.Get("project"); err == nil && exists {
		fmt.Printf("Project: %s\n", value)
	}

	fmt.Printf("Store contains %d items\n", store.Len())

	fmt.Println()
}

func demo3JSONStore() {
	fmt.Println("Demo 3: JSON Store with Structs")
	fmt.Println("--------------------------------")

	type User struct {
		Name    string
		Age     int
		Email   string
		IsAdmin bool
	}

	store := skiplist.NewJSONStore[User]()

	// Store complex objects
	store.Set("user:1", User{
		Name:    "Alice",
		Age:     30,
		Email:   "alice@example.com",
		IsAdmin: true,
	})

	store.Set("user:2", User{
		Name:    "Bob",
		Age:     25,
		Email:   "bob@example.com",
		IsAdmin: false,
	})

	// Retrieve and display
	if user, exists, err := store.Get("user:1"); err == nil && exists {
		fmt.Printf("User 1: %s (Age: %d, Admin: %v)\n", user.Name, user.Age, user.IsAdmin)
	}

	if user, exists, err := store.Get("user:2"); err == nil && exists {
		fmt.Printf("User 2: %s (Age: %d, Admin: %v)\n", user.Name, user.Age, user.IsAdmin)
	}

	// Update a user
	store.Set("user:1", User{
		Name:    "Alice",
		Age:     31,
		Email:   "alice@example.com",
		IsAdmin: true,
	})

	if user, exists, err := store.Get("user:1"); err == nil && exists {
		fmt.Printf("Updated User 1: %s (Age: %d)\n", user.Name, user.Age)
	}

	fmt.Println()
}

func demo4OrderedIteration() {
	fmt.Println("Demo 4: Ordered Iteration")
	fmt.Println("-------------------------")

	sl := skiplist.New()

	// Insert items in random order
	items := map[string]string{
		"zebra":    "black and white",
		"apple":    "red fruit",
		"dog":      "loyal pet",
		"banana":   "yellow fruit",
		"cat":      "independent pet",
		"elephant": "large mammal",
	}

	for k, v := range items {
		sl.Set([]byte(k), []byte(v))
	}

	fmt.Println("Items in sorted order:")
	sl.Range(func(key, value []byte) bool {
		fmt.Printf("  %-10s: %s\n", key, value)
		return true
	})

	fmt.Printf("\nTotal items: %d\n", sl.Len())

	// Demonstrate early stop
	fmt.Println("\nFirst 3 items only:")
	count := 0
	sl.Range(func(key, value []byte) bool {
		fmt.Printf("  %-10s: %s\n", key, value)
		count++
		return count < 3
	})

	fmt.Println()
}
