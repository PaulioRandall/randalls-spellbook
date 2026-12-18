package synk

import (
	"sync"
)

// Cutex encapsulates a Mutex-Cond pair from Go's standard
// sync package.
type Cutex struct {
	*sync.Mutex
	*sync.Cond
}

// NewCutex returns a new Cutex. Both Mutex and Cond are
// pointers so Cutex can be passed as value.
func NewCutex() Cutex {
	mutex := sync.Mutex{}
	return Cutex{
		Mutex: &mutex,
		Cond:  sync.NewCond(&mutex),
	}
}

// RWCutex encapsulates a RWMutex-Cond pair from Go's
// standard sync package.
type RWCutex struct {
	*sync.RWMutex
	*sync.Cond
}

// NewRWCutex returns a new RWCutex. Both RWMutex and Cond
// are pointers so RWCutex can be passed as value.
func NewRWCutex() RWCutex {
	mutex := sync.RWMutex{}
	return RWCutex{
		RWMutex: &mutex,
		Cond:    sync.NewCond(&mutex),
	}
}
