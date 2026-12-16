package waitex

import (
	"sync"
)

// TODO: Needs testing.

type waitexEntry struct {
	waiter sync.WaitGroup
	met    bool
}

func newWaitexEntry() *waitexEntry {
	we := &waitexEntry{}
	we.waiter.Add(1)
	return we
}

func (we *waitexEntry) setMet(met bool) {
	if !met && we.met {
		we.met = false
		we.waiter.Add(1)
		return
	}

	if met && !we.met {
		we.met = true
		we.waiter.Add(-1)
	}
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
	w.AddOrReset(names...)
	return w
}

// Add creates the named conditions. Existing named
// conditions are ignored.
func (w *Waitex) Add(names ...string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if _, ok := w.entries[name]; !ok {
			w.entries[name] = newWaitexEntry()
		}
	}
}

// AddOrReset creates the named conditions. If a named
// condition already exists, it will be set as unmet.
func (w *Waitex) AddOrReset(names ...string) {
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

// Drop removes the named conditions. A condition will be
// set as met, and waiters notified, before being removed.
func (w *Waitex) Drop(names ...string) {
	w.mutex.Lock()
	defer w.mutex.Unlock()

	for _, name := range names {
		if entry, ok := w.entries[name]; ok {
			delete(w.entries, name)
			entry.setMet(true)
		}
	}
}

// SetMet sets the named conditions as met or unmet.
// Unknown names will be ignored.
func (w *Waitex) SetMet(met bool, names ...string) {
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
	w.SetMet(true, names...)
}

// Unmet sets all named conditions as unmet. Unknown names
// will be ignored.
func (w *Waitex) Unmet(names ...string) {
	w.SetMet(false, names...)
}

// WaitFor suspends execution until the specified condition
// has been met. If the named condition is already met or
// does not exist then the function exits immediately.
func (w *Waitex) WaitFor(name string) {
	for true {
		w.mutex.Lock()
		entry, ok := w.entries[name]
		w.mutex.Unlock()

		if !ok || entry.met {
			return
		}

		entry.waiter.Wait()
	}
}

// WaitForEach suspends execution until the specified
// conditions have been met. Unknown conditions are
// ignored. Once a condition has been met, reseting it
// will not readd it the list of conditions being waited
// on.
func (w *Waitex) WaitForEach(names ...string) {
	var wg sync.WaitGroup

	for _, name := range names {
		wg.Go(func() {
			w.WaitFor(name)
		})
	}

	wg.Wait()
}

// WaitForAll suspends execution until all unmet conditions
// within the Waitex have been met. Unknown conditions are
// ignored. Once a condition has been met, reseting it
// will not readd it the list of conditions being waited
// on.
func (w *Waitex) WaitForAll() {
	var wg sync.WaitGroup

	w.mutex.Lock()
	for name := range w.entries {
		wg.Go(func() {
			w.WaitFor(name)
		})
	}
	w.mutex.Unlock()

	wg.Wait()
}
