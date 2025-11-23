package skiplist

import (
	"fmt"
	"math/rand"
	"testing"
)

func BenchmarkSet(b *testing.B) {
	sl := New()
	keys := make([][]byte, b.N)
	values := make([][]byte, b.N)
	
	for i := 0; i < b.N; i++ {
		keys[i] = []byte(fmt.Sprintf("key%d", i))
		values[i] = []byte(fmt.Sprintf("value%d", i))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Set(keys[i], values[i])
	}
}

func BenchmarkGet(b *testing.B) {
	sl := New()
	
	// Pre-populate with data
	for i := 0; i < 10000; i++ {
		sl.Set([]byte(fmt.Sprintf("key%d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	keys := make([][]byte, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = []byte(fmt.Sprintf("key%d", i%10000))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Get(keys[i])
	}
}

func BenchmarkDelete(b *testing.B) {
	sl := New()
	
	// Pre-populate with data
	for i := 0; i < b.N; i++ {
		sl.Set([]byte(fmt.Sprintf("key%d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	keys := make([][]byte, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = []byte(fmt.Sprintf("key%d", i))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Delete(keys[i])
	}
}

func BenchmarkRandomOperations(b *testing.B) {
	sl := New()
	r := rand.New(rand.NewSource(42))
	
	operations := make([]int, b.N)
	keys := make([][]byte, b.N)
	values := make([][]byte, b.N)
	
	for i := 0; i < b.N; i++ {
		operations[i] = r.Intn(3)
		keys[i] = []byte(fmt.Sprintf("key%d", r.Intn(1000)))
		values[i] = []byte(fmt.Sprintf("value%d", r.Intn(1000)))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		switch operations[i] {
		case 0:
			sl.Set(keys[i], values[i])
		case 1:
			sl.Get(keys[i])
		case 2:
			sl.Delete(keys[i])
		}
	}
}

func BenchmarkRange(b *testing.B) {
	sl := New()
	
	// Pre-populate with data
	for i := 0; i < 1000; i++ {
		sl.Set([]byte(fmt.Sprintf("key%04d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Range(func(key, value []byte) bool {
			return true
		})
	}
}

func BenchmarkStringStoreSet(b *testing.B) {
	store := NewStringStore()
	keys := make([]string, b.N)
	values := make([]string, b.N)
	
	for i := 0; i < b.N; i++ {
		keys[i] = fmt.Sprintf("key%d", i)
		values[i] = fmt.Sprintf("value%d", i)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.Set(keys[i], values[i])
	}
}

func BenchmarkStringStoreGet(b *testing.B) {
	store := NewStringStore()
	
	// Pre-populate with data
	for i := 0; i < 10000; i++ {
		store.Set(fmt.Sprintf("key%d", i), fmt.Sprintf("value%d", i))
	}
	
	keys := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = fmt.Sprintf("key%d", i%10000)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.Get(keys[i])
	}
}

func BenchmarkJSONStoreSet(b *testing.B) {
	type TestData struct {
		Name  string
		Value int
	}
	
	store := NewJSONStore[TestData]()
	data := make([]TestData, b.N)
	keys := make([]string, b.N)
	
	for i := 0; i < b.N; i++ {
		keys[i] = fmt.Sprintf("key%d", i)
		data[i] = TestData{Name: fmt.Sprintf("name%d", i), Value: i}
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.Set(keys[i], data[i])
	}
}

func BenchmarkJSONStoreGet(b *testing.B) {
	type TestData struct {
		Name  string
		Value int
	}
	
	store := NewJSONStore[TestData]()
	
	// Pre-populate with data
	for i := 0; i < 10000; i++ {
		store.Set(fmt.Sprintf("key%d", i), TestData{Name: fmt.Sprintf("name%d", i), Value: i})
	}
	
	keys := make([]string, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = fmt.Sprintf("key%d", i%10000)
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.Get(keys[i])
	}
}

// Comparison benchmarks with different sizes

func BenchmarkSetSize1K(b *testing.B) {
	benchmarkSetWithSize(b, 1000)
}

func BenchmarkSetSize10K(b *testing.B) {
	benchmarkSetWithSize(b, 10000)
}

func BenchmarkSetSize100K(b *testing.B) {
	benchmarkSetWithSize(b, 100000)
}

func benchmarkSetWithSize(b *testing.B, size int) {
	sl := New()
	
	// Pre-populate to size
	for i := 0; i < size; i++ {
		sl.Set([]byte(fmt.Sprintf("key%d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Set([]byte(fmt.Sprintf("newkey%d", i)), []byte(fmt.Sprintf("newvalue%d", i)))
	}
}

func BenchmarkGetSize1K(b *testing.B) {
	benchmarkGetWithSize(b, 1000)
}

func BenchmarkGetSize10K(b *testing.B) {
	benchmarkGetWithSize(b, 10000)
}

func BenchmarkGetSize100K(b *testing.B) {
	benchmarkGetWithSize(b, 100000)
}

func benchmarkGetWithSize(b *testing.B, size int) {
	sl := New()
	
	// Pre-populate to size
	for i := 0; i < size; i++ {
		sl.Set([]byte(fmt.Sprintf("key%d", i)), []byte(fmt.Sprintf("value%d", i)))
	}
	
	keys := make([][]byte, b.N)
	for i := 0; i < b.N; i++ {
		keys[i] = []byte(fmt.Sprintf("key%d", i%size))
	}
	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Get(keys[i])
	}
}
