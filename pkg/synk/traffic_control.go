package synk

import (
	"sort"
	"sync"
)

// TrafficControl encapsulates a named set of TrafficLights
// used for waiting and signalling between goroutines.
//
// Trafficlights does not provide resource locking or
// mutually exclusive sync features, just signalling and
// waiting similar to your typical traffic control systems.
type TrafficControl struct {
	mutex  sync.Mutex
	lights map[string]*TrafficLight
}

// NewTrafficControl creates a new set of lights with
// optional TrafficLights, all initialised as red.
func NewTrafficControl(names ...string) *TrafficControl {
	tc := &TrafficControl{
		lights: map[string]*TrafficLight{},
	}
	tc.Create(names...)
	return tc
}

// Add adds the TrafficLight with the given name. Panic
// ensues if a name is already in use.
//
// The TrafficLight does not have to be unique, that is,
// it's possible to have a single TrafficLight with
// different names for signalling different things at the
// same time.
func (tc *TrafficControl) Add(name string, light *TrafficLight) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	if _, ok := tc.lights[name]; ok {
		panic("Named singal head already exists")
	}

	tc.lights[name] = light
}

// Create creates the named TrafficLights, initialised as
// red. Existing names are ignored. This is the recommended
// way to add new lights.
func (tc *TrafficControl) Create(names ...string) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	for _, name := range names {
		if _, ok := tc.lights[name]; !ok {
			tc.lights[name] = NewTrafficLight()
		}
	}
}

// CreateOrSetRed creates the named TrafficLights,
// initialised as red. If a light already exists, it will
// be set as red. If no names are passed then all lights
// will be set to red.
func (tc *TrafficControl) CreateOrSetRed(names ...string) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	for _, name := range tc.getNamesIfEmpty(names) {
		if light, ok := tc.lights[name]; ok {
			light.SetRed()
		} else {
			tc.lights[name] = NewTrafficLight()
		}
	}
}

// Get returns the named TrafficLight, or nil if no such
// entry exists.
func (tc *TrafficControl) Get(name string) *TrafficLight {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	return tc.lights[name]
}

// Delete removes the named TrafficLight. Each light will
// be set as green during removal. If no names are
// passed then all lights are removed.
func (tc *TrafficControl) Delete(names ...string) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	for _, name := range tc.getNamesIfEmpty(names) {
		if light, ok := tc.lights[name]; ok {
			delete(tc.lights, name)
			light.SetGreen()
		}
	}
}

// SetGreen sets the named TrafficLights to green. Unknown
// names will be ignored. If no names are passed then the
// all lights are set to green.
func (tc *TrafficControl) SetGreen(names ...string) {
	tc.setAll(true, names...)
}

// SetRed sets the named TrafficLights to red. Unknown
// names are ignored. If no names are passed then all
// lights are set to red.
func (tc *TrafficControl) SetRed(names ...string) {
	tc.setAll(false, names...)
}

// AnyGreens returns true if any of the named TrafficLights
// are green. Unknown conditions are ignored. If no names
// are passed then all lights are contained lights are
// checked.
func (tc *TrafficControl) AnyGreens(names ...string) bool {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	for _, name := range tc.getNamesIfEmpty(names) {
		if tc.lights[name].IsGreen() {
			return true
		}
	}

	return false
}

// AnyReds returns true if any of the named TrafficLights
// are red. Unknown lights are ignored. If no names are
// passed then all lights contained are checked.
func (tc *TrafficControl) AnyReds(names ...string) bool {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	for _, name := range tc.getNamesIfEmpty(names) {
		if tc.lights[name].IsRed() {
			return true
		}
	}

	return false
}

// Names returns an unordered list of all TrafficLight
// names.
func (tc *TrafficControl) Names() []string {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	return tc.getNames()
}

// NamesSorted returns an ordered list of names, as defined
// by sort.Strings. If no names are passed then
// [TrafficControl.Names] is used. Always assign the
// result!
func (tc *TrafficControl) NamesSorted(names ...string) []string {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	names = tc.getNamesIfEmpty(names)
	sort.Strings(names)
	return names
}

// NameGreens filters the passed names to include only
// those contained with green TrafficLights or do not exist
// within the TrafficControl, i.e. passing the filtered
// names to [TrafficControl.WaitForGreen] will result in no
// waiting. If no names are passed then all lights
// contained are checked.
func (tc *TrafficControl) NameGreens(names ...string) []string {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	var result []string

	for _, name := range tc.getNamesIfEmpty(names) {
		if light, ok := tc.lights[name]; !ok || light.IsGreen() {
			result = append(result, name)
		}
	}

	return result
}

// NameReds filters the passed names to include only those
// with red TrafficLights, i.e. will be waited on when
// passed to [TrafficControl.WaitForGreen]. If no names are
// passed then all lights contained are checked.
func (tc *TrafficControl) NameReds(names ...string) []string {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	var result []string

	for _, name := range tc.getNamesIfEmpty(names) {
		if light, ok := tc.lights[name]; ok && light.IsRed() {
			result = append(result, name)
		}
	}

	return result
}

// WaitForGreen suspends execution until the named
// TrafficLights have turned green. Unknown names are
// ignored. Returns false only if all lights are green.
//
// Each light can be green at any point to count as
// condition met, i.e. setting a light to red again does
// not add it back to the wait list. Call the function in a
// loop that checks for red lights to achieve a strictly
// green set. If no names are passed then all lights
// contained are waited on.
func (tc *TrafficControl) WaitForGreen(names ...string) bool {
	var wg sync.WaitGroup
	var anyReds bool

	tc.mutex.Lock()

	for _, name := range tc.getNamesIfEmpty(names) {
		light, ok := tc.lights[name]

		if !ok || light.IsGreen() {
			continue
		}

		anyReds = true
		wg.Go(func() {
			light.WaitForGreen()
		})
	}

	tc.mutex.Unlock()

	wg.Wait()
	return anyReds
}

func (tc *TrafficControl) setAll(wantGreen bool, names ...string) {
	tc.mutex.Lock()
	defer tc.mutex.Unlock()

	for _, name := range tc.getNamesIfEmpty(names) {
		if light, ok := tc.lights[name]; ok {
			light.Set(wantGreen)
		}
	}
}

func (tc *TrafficControl) getNamesIfEmpty(names []string) []string {
	if len(names) > 0 {
		return names
	}
	return tc.getNames()
}

func (tc *TrafficControl) getNames() []string {
	result := make([]string, len(tc.lights))

	i := 0
	for name := range tc.lights {
		result[i] = name
		i++
	}

	return result
}
