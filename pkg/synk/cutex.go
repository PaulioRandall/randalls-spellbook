package synk

import (
	"sync"
)

// TODO: Needs testing

// TODO: LockWait() - locks then waits for signal
// TODO: WaitUnlock() - waits then unlocks on signal
// TODO: GetValue() - gets value safely
// TODO: SetValue(v) - sets value safely
// TODO: Do(f) - safely performs an action with the value

// Cutex encapsulates a value along with a Mutex-Cond pair
// from Go's standard sync package to safely manage
// resource access.
type Cutex[T any] struct {
	Value T
	*sync.Mutex
	*sync.Cond
}

// NewCutex returns a new Cutex. Both Mutex and Cond are
// pointers so Cutex can be passed as value.
func NewCutex[T any]() Cutex[T] {
	mutex := sync.Mutex{}
	return Cutex[T]{
		Mutex: &mutex,
		Cond:  sync.NewCond(&mutex),
	}
}

// RWCutex encapsulates a value along with a RWMutex-Cond
// pair from Go's standard sync package to safely manage
// resource access.
type RWCutex[T any] struct {
	Value T
	*sync.RWMutex
	*sync.Cond
}

// NewRWCutex returns a new RWCutex. Both RWMutex and Cond
// are pointers so RWCutex can be passed as value.
func NewRWCutex[T any]() RWCutex[T] {
	mutex := sync.RWMutex{}
	return RWCutex[T]{
		RWMutex: &mutex,
		Cond:    sync.NewCond(&mutex),
	}
}
