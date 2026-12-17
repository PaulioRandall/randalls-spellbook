package trafficlights

import (
	"sort"
	"sync"
)

// TODO: Needs testing.

// SignalSet is a set of named [SignalHead].
type SignalSet struct {
	mutex sync.Mutex
	heads map[string]*SignalHead
}

// NewSignalSet creates a new set of signals with optional
// signal heads, all initialised as red.
func NewSignalSet(names ...string) *SignalSet {
	ss := &SignalSet{
		heads: map[string]*SignalHead{},
	}

	if len(names) > 0 {
		ss.Create(names...)
	}

	return ss
}

// Add adds the signal head with the given name. Panic
// ensues if a name is already in use.
//
// The SignalHead does not have to be unique, that is, it's
// possible to have a single SignalHead with different
// names for signalling different things at the same time.
func (ss *SignalSet) Add(name string, sh *SignalHead) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	if _, ok := ss.heads[name]; ok {
		panic("Named singal head already exists")
	}

	ss.heads[name] = sh
}

// Create creates the named signal heads, initialised as
// red. Existing names are ignored. This is the recommended
// way to add new signal heads.
func (ss *SignalSet) Create(names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range names {
		if _, ok := ss.heads[name]; !ok {
			ss.heads[name] = NewSignalHead()
		}
	}
}

// CreateOrSetRed creates the named signal heads,
// initialised as red. If a signal head already exists, it
// will be set as red.
func (ss *SignalSet) CreateOrSetRed(names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range names {
		if sh, ok := ss.heads[name]; ok {
			sh.SetRed()
		} else {
			ss.heads[name] = NewSignalHead()
		}
	}
}

// Get returns the named SignalHead, or nil if no such
// entry exists.
func (ss *SignalSet) Get(name string) *SignalHead {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	return ss.heads[name]
}

// Delete removes the named signal heads. Each signal head
// will be set as green during removal.
func (ss *SignalSet) Delete(names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range names {
		if sh, ok := ss.heads[name]; ok {
			delete(ss.heads, name)
			sh.SetGreen()
		}
	}
}

func (ss *SignalSet) setAll(wantGreen bool, names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range names {
		if sh, ok := ss.heads[name]; ok {
			sh.Set(wantGreen)
		}
	}
}

// SetGreen sets the named signal heads to green. Unknown
// names will be ignored.
func (ss *SignalSet) SetGreen(names ...string) {
	ss.setAll(true, names...)
}

// SetRed sets the named signal heads to red. Unknown names
// will be ignored.
func (ss *SignalSet) SetRed(names ...string) {
	ss.setAll(false, names...)
}

// AnyGreens returns true if any of the named signal heads
// are green. Unknown conditions are ignored.
func (ss *SignalSet) AnyGreens(names ...string) bool {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range names {
		if ss.heads[name].IsGreen() {
			return true
		}
	}

	return false
}

// AnyReds returns true if any of the named signal heads
// are red. Unknown signal heads are ignored.
func (ss *SignalSet) AnyReds(names ...string) bool {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range names {
		if ss.heads[name].IsRed() {
			return true
		}
	}

	return false
}

// Names returns an unordered list of all signal head
// names.
func (ss *SignalSet) Names() []string {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	result := make([]string, len(ss.heads))

	i := 0
	for name := range ss.heads {
		result[i] = name
		i++
	}

	return result
}

// NamesSorted returns an ordered list of all signal head
// names, as defined by sort.Strings.
func (ss *SignalSet) NamesSorted() []string {
	names := ss.Names()
	sort.Strings(names)
	return names
}

// NameGreens filters the passed names to include only
// those with green signal heads or do not exist within the
// signal set, i.e. passing the filtered names to
// [SignalSet.WaitFor] will result in no waiting.
func (ss *SignalSet) NameGreens(names ...string) []string {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	var result []string

	for _, name := range names {
		if sh, ok := ss.heads[name]; !ok || sh.IsGreen() {
			result = append(result, name)
		}
	}

	return result
}

// NameReds filters the passed names to include only those
// with red signal heads, i.e. will be waited on when
// passed to [SignalSet.WaitFor].
func (ss *SignalSet) NameReds(names ...string) []string {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	var result []string

	for _, name := range names {
		if sh, ok := ss.heads[name]; ok && sh.IsRed() {
			result = append(result, name)
		}
	}

	return result
}

// WaitForGreen suspends execution until the named signal
// heads have turned green. Unknown names are ignored.
//
// Each signal head can be green at any point to count as
// condition met, i.e. setting the signal head to red again
// does not add it back to the list of signals being
// waited on. Call the function in a loop that checks for
// red signals to achieve a strictly green set.
func (ss *SignalSet) WaitForGreen(names ...string) {
	var wg sync.WaitGroup
	ss.mutex.Lock()

	for _, name := range names {
		sh, ok := ss.heads[name]

		if !ok || sh.IsGreen() {
			continue
		}

		wg.Go(func() {
			sh.WaitForGreen()
		})
	}

	ss.mutex.Unlock()
	wg.Wait()
}
