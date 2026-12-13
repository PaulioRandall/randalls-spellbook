package mutexmap

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_MutexMap_Has_1(t *testing.T) {
	// Take an item.

	m := New[string, int]()
	m.entries["abc"] = 123

	require.Equal(t, true, m.Has("abc"))
	require.Equal(t, false, m.Has("xyz"))
}

func Test_MutexMap_Take_1(t *testing.T) {
	// Take an item.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456

	require.Equal(t, 123, m.Take("abc"))
	require.Equal(t, 456, m.Take("efg"))
}

func Test_MutexMap_Get_1(t *testing.T) {
	// Get an item.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456

	v, _ := m.Get("abc")
	require.Equal(t, 123, v)

	v, _ = m.Get("efg")
	require.Equal(t, 456, v)
}

func Test_MutexMap_Keys_1(t *testing.T) {
	// Get a slice of the keys.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456

	keys := m.Keys()
	require.Contains(t, keys, "abc")
	require.Contains(t, keys, "efg")
	require.Equal(t, 2, len(keys))
}

func Test_MutexMap_Values_1(t *testing.T) {
	// Get a slice of the values.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456

	values := m.Values()
	require.Contains(t, values, 123)
	require.Contains(t, values, 456)
	require.Equal(t, 2, len(values))
}

func Test_MutexMap_Put_1(t *testing.T) {
	// Put an item.

	m := New[string, int]()
	m.Put("abc", 123)
	m.Put("efg", 456)

	require.Equal(t, 123, m.entries["abc"])
	require.Equal(t, 456, m.entries["efg"])
	require.Equal(t, 2, len(m.entries))
}

func Test_MutexMap_Delete_1(t *testing.T) {
	// Delete an item.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456

	m.Delete("abc")

	_, ok := m.entries["abc"]
	require.Equal(t, false, ok)

	_, ok = m.entries["efg"]
	require.Equal(t, true, ok)
}

func Test_MutexMap_Range_1(t *testing.T) {
	// Delete an item.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456
	m.entries["hij"] = 789

	var keys []string

	for k, v := range m.Range() {
		keys = append(keys, k)
		if v == 123 {
			m.Delete(k)
		}
	}

	require.Contains(t, keys, "abc")
	require.Contains(t, keys, "efg")
	require.Contains(t, keys, "hij")
	require.Equal(t, 3, len(keys))
}

func newMutexMapEntry[K comparable, V any](
	m *MutexMap[K, V],
	k K,
	v V,
) MutexMapEntry[K, V] {
	return MutexMapEntry[K, V]{
		m:     m,
		Key:   k,
		Value: v,
	}
}

func Test_MutexMap_Entries_1(t *testing.T) {
	// Get the entries.

	m := New[string, int]()
	m.entries["abc"] = 123
	m.entries["efg"] = 456
	m.entries["hij"] = 789

	entries := m.Entries()
	require.Contains(t, entries, newMutexMapEntry(m, "abc", 123))
	require.Contains(t, entries, newMutexMapEntry(m, "efg", 456))
	require.Contains(t, entries, newMutexMapEntry(m, "hij", 789))
	require.Equal(t, 3, len(entries))
}

func Test_MutexMapEntry_Exists_1(t *testing.T) {
	// Entry exists or not in MutexMap.

	m := New[string, int]()
	m.entries["abc"] = 123

	me := newMutexMapEntry(m, "abc", 123)
	require.Equal(t, true, me.Exists())

	me.Key = "xyz"
	require.Equal(t, false, me.Exists())
}

func Test_MutexMapEntry_Latest_1(t *testing.T) {
	// Entry latests from MutexMap.

	m := New[string, int]()
	me := newMutexMapEntry(m, "abc", 123)
	m.entries["abc"] = 456

	v, _ := me.Latest()
	require.Equal(t, 456, v)
}

func Test_MutexMapEntry_Replace_1(t *testing.T) {
	// Entry replaces the value in MutexMap wwithout changing
	// th value in MutexMapEntry.

	m := New[string, int]()
	m.entries["abc"] = 123

	me := newMutexMapEntry(m, "abc", 123)
	me.Replace(456)

	require.Equal(t, 123, me.Value)
	require.Equal(t, 456, m.entries["abc"])
}

func Test_MutexMapEntry_Delete_1(t *testing.T) {
	// Entry deletes the key-value pair from MutexMap.

	m := New[string, int]()
	m.entries["abc"] = 123

	me := newMutexMapEntry(m, "abc", 123)
	me.Delete()

	_, ok := m.entries["abc"]
	require.Equal(t, false, ok)
}
