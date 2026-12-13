package mutexmap

import (
	"fmt"
)

func Example() {
	m := New[string, int]()

	m.Put("A", 1)
	m.Put("B", 2)
	m.Put("C", 3)

	if v, ok := m.Get("A"); ok {
		fmt.Println(v)
	}

	if m.Has("B") {
		// Take only returns the value, maybe zero value.
		fmt.Println(m.Take("B"))
	}

	m.Delete("B")
	fmt.Printf("New length: %d\n", m.Len())

	// Range over map.
	for _, _ = range m.Range() {
		//
	}

	// Slice of keys.
	for _, _ = range m.Keys() {
		//
	}

	// Slice of values.
	for _, _ = range m.Values() {
		//
	}

	// Slice of entries.
	for _, entry := range m.Entries() {
		_, _ = entry.Key, entry.Value
	}

	entry, _ := m.Entry("C")
	fmt.Println(entry.String())

	// Replace value in the map, but entry.Value remains the
	// same.
	entry.Replace(4)
	fmt.Printf("%s: %d\n", entry.Key, m.Take(entry.Key))

	// Manually update value in entry.
	entry.Value, _ = entry.Latest()
	fmt.Println(entry.String())

	// Remove entry from the map.
	entry.Delete()
	fmt.Printf("%s exists? %v\n", entry.Key, entry.Exists())
	// Output:
	// 1
	// 2
	// New length: 2
	// C: 3
	// C: 4
	// C: 4
	// C exists? false
}
