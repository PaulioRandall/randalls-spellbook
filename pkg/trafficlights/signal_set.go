package trafficlights

import (
	"sort"
	"sync"
)

// SignalSet is a set of named [SignalHead]. Concurrency
// safe.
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
	ss.Create(names...)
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
// will be set as red. If no names are passed then the
// entire signal set is set red.
func (ss *SignalSet) CreateOrSetRed(names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range ss.getNamesIfEmpty(names) {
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
// will be set as green during removal. If no names are
// passed then the entire signal set is cleared.
func (ss *SignalSet) Delete(names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range ss.getNamesIfEmpty(names) {
		if sh, ok := ss.heads[name]; ok {
			delete(ss.heads, name)
			sh.SetGreen()
		}
	}
}

// SetGreen sets the named signal heads to green. Unknown
// names will be ignored. If no names are passed then the
// entire signal set is set to green.
func (ss *SignalSet) SetGreen(names ...string) {
	ss.setAll(true, names...)
}

// SetRed sets the named signal heads to red. Unknown names
// will be ignored. If no names are passed then the entire
// signal set is set to red.
func (ss *SignalSet) SetRed(names ...string) {
	ss.setAll(false, names...)
}

// AnyGreens returns true if any of the named signal heads
// are green. Unknown conditions are ignored. If no names
// are passed then the entire signal set is evaluated.
func (ss *SignalSet) AnyGreens(names ...string) bool {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range ss.getNamesIfEmpty(names) {
		if ss.heads[name].IsGreen() {
			return true
		}
	}

	return false
}

// AnyReds returns true if any of the named signal heads
// are red. Unknown signal heads are ignored. If no names
// are passed then the entire signal set is evaluated.
func (ss *SignalSet) AnyReds(names ...string) bool {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range ss.getNamesIfEmpty(names) {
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

	return ss.getNames()
}

// NamesSorted returns an ordered list of names, as defined
// by sort.Strings. If no names are passed then
// [SignalSet.Names] is used. Always assign the result!
func (ss *SignalSet) NamesSorted(names ...string) []string {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	names = ss.getNamesIfEmpty(names)
	sort.Strings(names)
	return names
}

// NameGreens filters the passed names to include only
// those with green signal heads or do not exist within the
// signal set, i.e. passing the filtered names to
// [SignalSet.WaitFor] will result in no waiting. If no
// names are passed then the entire signal set is
// evaluated.
func (ss *SignalSet) NameGreens(names ...string) []string {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	var result []string

	for _, name := range ss.getNamesIfEmpty(names) {
		if sh, ok := ss.heads[name]; !ok || sh.IsGreen() {
			result = append(result, name)
		}
	}

	return result
}

// NameReds filters the passed names to include only those
// with red signal heads, i.e. will be waited on when
// passed to [SignalSet.WaitFor]. If no names are passed
// then the entire signal set is evaluated.
func (ss *SignalSet) NameReds(names ...string) []string {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	var result []string

	for _, name := range ss.getNamesIfEmpty(names) {
		if sh, ok := ss.heads[name]; ok && sh.IsRed() {
			result = append(result, name)
		}
	}

	return result
}

// WaitForGreen suspends execution until the named signal
// heads have turned green. Unknown names are ignored.
// Returns false only if all signals are green.
//
// Each signal head can be green at any point to count as
// condition met, i.e. setting the signal head to red again
// does not add it back to the list of signals being
// waited on. Call the function in a loop that checks for
// red signals to achieve a strictly green set. If no names
// are passed then the entire signal set is waited on.
func (ss *SignalSet) WaitForGreen(names ...string) bool {
	var wg sync.WaitGroup
	var anyReds bool

	ss.mutex.Lock()

	for _, name := range ss.getNamesIfEmpty(names) {
		sh, ok := ss.heads[name]

		if !ok || sh.IsGreen() {
			continue
		}

		anyReds = true
		wg.Go(func() {
			sh.WaitForGreen()
		})
	}

	ss.mutex.Unlock()

	wg.Wait()
	return anyReds
}

func (ss *SignalSet) setAll(wantGreen bool, names ...string) {
	ss.mutex.Lock()
	defer ss.mutex.Unlock()

	for _, name := range ss.getNamesIfEmpty(names) {
		if sh, ok := ss.heads[name]; ok {
			sh.Set(wantGreen)
		}
	}
}

func (ss *SignalSet) getNamesIfEmpty(names []string) []string {
	if len(names) > 0 {
		return names
	}
	return ss.getNames()
}

func (ss *SignalSet) getNames() []string {
	result := make([]string, len(ss.heads))

	i := 0
	for name := range ss.heads {
		result[i] = name
		i++
	}

	return result
}
