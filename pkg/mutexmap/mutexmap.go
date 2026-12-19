package mutexmap

import (
	"fmt"
	"iter"
	"sync"
)

// MutexMap is a primitive synchronised map.
type MutexMap[K comparable, V any] struct {
	lock    sync.RWMutex
	waiter  *sync.Cond
	entries map[K]V
}

// New returns a new MutexMap.
func New[K comparable, V any]() *MutexMap[K, V] {
	m := &MutexMap[K, V]{
		entries: map[K]V{},
	}
	m.waiter = sync.NewCond(&m.lock)
	return m
}

// Len returns the number of entries in the map.
func (m *MutexMap[K, V]) Len() int {
	m.lock.RLock()
	defer m.lock.RUnlock()

	return len(m.entries)
}

// Has returns true if the key is in the map.
func (m *MutexMap[K, V]) Has(k K) bool {
	m.lock.RLock()
	defer m.lock.RUnlock()

	_, ok := m.entries[k]
	return ok
}

// Take returns the value for the given key. If the key
// isn't in the map then zero value of K is returned.
func (m *MutexMap[K, V]) Take(k K) V {
	m.lock.RLock()
	defer m.lock.RUnlock()

	return m.entries[k]
}

// Get returns the value for a given key along with a bool
// to indicate if the map contained the entry.
func (m *MutexMap[K, V]) Get(k K) (V, bool) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	v, ok := m.entries[k]
	return v, ok
}

// Keys returns all keys as a slice.
func (m *MutexMap[K, V]) Keys() []K {
	m.lock.RLock()
	defer m.lock.RUnlock()

	keys := make([]K, len(m.entries))
	i := 0

	for k, _ := range m.entries {
		keys[i] = k
		i++
	}

	return keys
}

// Values returns all values as a slice.
func (m *MutexMap[K, V]) Values() []V {
	m.lock.RLock()
	defer m.lock.RUnlock()

	values := make([]V, len(m.entries))
	i := 0

	for _, v := range m.entries {
		values[i] = v
		i++
	}

	return values
}

// Put inserts a new key-value pair.
func (m *MutexMap[K, V]) Put(k K, v V) {
	m.lock.Lock()
	defer m.lock.Unlock()

	m.entries[k] = v
}

// Delete removes the entry with given key.
func (m *MutexMap[K, V]) Delete(k K) {
	m.lock.Lock()
	defer m.lock.Unlock()

	delete(m.entries, k)
	m.waiter.Broadcast()
}

// Range returns an iterator over the entries.
func (m *MutexMap[K, V]) Range() iter.Seq2[K, V] {
	locked := false

	return func(yield func(K, V) bool) {
		m.lock.RLock()
		locked = true

		defer func() {
			if locked {
				m.lock.RUnlock()
			}
		}()

		for k, v := range m.entries {
			locked = false
			m.lock.RUnlock()

			if !yield(k, v) {
				return
			}

			m.lock.RLock()
			locked = true
		}
	}
}

// WaitForEmpty suspends execution until the map is empty.
func (m *MutexMap[K, V]) WaitForEmpty() {
	m.lock.Lock()
	defer m.lock.Unlock()

	for len(m.entries) > 0 {
		m.waiter.Wait()
	}
}

// MutexMapEntry represents an entry in the map. The Value
// field does not change when the map updates but the map's
// current value can be obtained via [MutexMapEntry.Latest].
type MutexMapEntry[K comparable, V any] struct {
	m     *MutexMap[K, V]
	Key   K
	Value V
}

// Entries returns all key-value pairs as a slice of
// entries. The values within the entries do not reflect
// map changes unless explicitly updated.
func (m *MutexMap[K, V]) Entries() []MutexMapEntry[K, V] {
	m.lock.RLock()
	defer m.lock.RUnlock()

	result := make([]MutexMapEntry[K, V], len(m.entries))
	i := 0

	for k, v := range m.entries {
		result[i] = MutexMapEntry[K, V]{
			m:     m,
			Key:   k,
			Value: v,
		}
		i++
	}

	return result
}

// Entry returns the key-value pair for the specified key.
// The value within the entry will not reflect map changes
// unless explicitly updated.
func (m *MutexMap[K, V]) Entry(k K) (MutexMapEntry[K, V], bool) {
	m.lock.RLock()
	defer m.lock.RUnlock()

	v, ok := m.entries[k]
	me := MutexMapEntry[K, V]{
		m:     m,
		Key:   k,
		Value: v,
	}

	return me, ok
}

// Exists returns true if the key still exists in the map.
func (me *MutexMapEntry[K, V]) Exists() bool {
	return me.m.Has(me.Key)
}

// Lastest returns the current value in the map, which may
// differ from the Value field.
func (me *MutexMapEntry[K, V]) Latest() (V, bool) {
	return me.m.Get(me.Key)
}

// Replace replaces the map's current value with the passed
// value for this entry's key. The Value field will not be
// changed.
func (me *MutexMapEntry[K, V]) Replace(v V) {
	me.m.Put(me.Key, v)
}

// Delete removes the entry from the map, even if the value
// has changed.
func (me *MutexMapEntry[K, V]) Delete() {
	me.m.Delete(me.Key)
}

// String returns the entry as a human readable string.
func (me *MutexMapEntry[K, V]) String() string {
	return fmt.Sprintf("%v: %v", me.Key, me.Value)
}
