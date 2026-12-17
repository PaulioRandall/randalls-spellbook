package waitex

import (
	"sync"
)

// TODO: Needs testing.

type waitexEntry struct {
	done chan bool
	met  bool
}

func newWaitexEntry() *waitexEntry {
	done := make(chan bool)
	return &waitexEntry{
		done: done,
	}
}

func (we *waitexEntry) setMet(met bool) {
	if !met && we.met {
		we.met = false
		we.done = make(chan bool)
		return
	}

	if met && !we.met {
		we.met = true
		close(we.done)
	}
}

func (we *waitexEntry) wait() {
	<-we.done
}

// Waitex allows a set of named conditions to be created,
// waited on, flagged as met, and dropped entirely.
type Waitex struct {
	mutex   sync.Mutex
	entries map[string]*waitexEntry
}

// New creates a new Waitex instance with optional
// names initialised as unmet.
func New(names ...string) *Waitex {
	w := &Waitex{
		entries: map[string]*waitexEntry{},
	}
	w.Add(names...)
	return w
}

// Add creates the named conditions, initialised as unmet.
// Existing named conditions are ignored.
func (w *Waitex) Add(names ...string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if _, ok := w.entries[name]; !ok {
			w.entries[name] = newWaitexEntry()
		}
	}
}

// AddOrUnmet creates the named conditions, initialised as
// unmet. If a named condition already exists, it will be
// set as unmet.
func (w *Waitex) AddOrUnmet(names ...string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if entry, ok := w.entries[name]; ok {
			entry.setMet(false)
		} else {
			w.entries[name] = newWaitexEntry()
		}
	}
}

func (w *Waitex) setAllAs(met bool, names ...string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if entry, ok := w.entries[name]; ok {
			entry.setMet(met)
		}
	}
}

// Met sets the named conditions as met. Unknown names
// will be ignored.
func (w *Waitex) Met(names ...string) {
	w.setAllAs(true, names...)
}

// Unmet sets all named conditions as unmet. Unknown names
// will be ignored.
func (w *Waitex) Unmet(names ...string) {
	w.setAllAs(false, names...)
}

// Delete removes the named conditions. A condition will be
// set as met, and waiters notified, during removal.
func (w *Waitex) Delete(names ...string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if entry, ok := w.entries[name]; ok {
			delete(w.entries, name)
			entry.setMet(true)
		}
	}
}

// AnyMet returns true if any of the passed conditions
// has been met. Unknown conditions are ignored.
func (w *Waitex) AnyMet(names ...string) bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if w.entries[name].met {
			return true
		}
	}

	return false
}

// AnyUnet returns true if any of the passed conditions
// are unmet. Unknown conditions are ignored.
func (w *Waitex) AnyUnmet(names ...string) bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if !w.entries[name].met {
			return true
		}
	}

	return false
}

// Names returns a list of all condition names, both met
// and unmet.
func (w *Waitex) Names() []string {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	result := make([]string, len(w.entries))

	i := 0
	for name := range w.entries {
		result[i] = name
		i++
	}

	return result
}

// NameMet filters the passed names to include only those
// with met conditions or are not within the Waitex, i.e.
// passing the filtered names to [Waitex.WaitFor] will
// result in no waiting.
func (w *Waitex) NameMet(names ...string) []string {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	var result []string

	for _, name := range names {
		if entry, ok := w.entries[name]; !ok || entry.met {
			result = append(result, name)
		}
	}

	return result
}

// NameUnmet filters the passed names to include only those
// with unmet conditions, i.e. will be waited on when
// passed to [Waitex.WaitFor].
func (w *Waitex) NameUnmet(names ...string) []string {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	var result []string

	for _, name := range names {
		if entry, ok := w.entries[name]; ok && !entry.met {
			result = append(result, name)
		}
	}

	return result
}

// WaitFor suspends execution until the specified
// conditions have been met. Unknown conditions are
// ignored. Each named condition only has to be met once
// for execution to resume, i.e. reseting the condition
// does not add it back into the wait list.
func (w *Waitex) WaitFor(names ...string) {
	var wg sync.WaitGroup
	w.mutex.Lock()

	for _, name := range names {
		entry, ok := w.entries[name]

		if !ok || entry.met {
			continue
		}

		wg.Go(func() {
			entry.wait()
		})
	}

	w.mutex.Unlock()
	wg.Wait()
}
