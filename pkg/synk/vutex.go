package synk

import (
	"sync"
)

// Vutex embeds a Cutex, encapsulates a value, and
// provides supporting functions for safe resource sharing.
// Always use [NewVutex] to create a new instance.
type Vutex[T any] struct {
	Cutex
	Value T
}

// NewVutex returns a new Vutex.
func NewVutex[T any]() *Vutex[T] {
	v := &Vutex[T]{}
	v.Cutex.Cond = sync.NewCond(&v.Cutex.Mutex)
	return v
}

// Get safely returns the value by locking for the
// access.
func (v *Vutex[T]) Get() T {
	v.Lock()
	defer v.Unlock()

	return v.Value
}

// Set safely sets the value by locking for the
// access.
func (v *Vutex[T]) Set(val T) {
	v.Lock()
	defer v.Unlock()

	v.Value = val
}

// Reset safely sets the value to T's zero value by
// locking for the access.
func (v *Vutex[T]) Reset() {
	v.Lock()
	defer v.Unlock()

	var zero T
	v.Value = zero
}

// Update locks, runs the passed function with the value
// as the argument, sets Vutex.Value as the return value,
// then unlocks. Since the lock is held for the duration,
// calling receiving functions, from inside the passed
// function, that obtain or release the lock is not
// permitted.
func (v *Vutex[T]) Update(f func(T) T) {
	v.Lock()
	defer v.Unlock()
	v.Value = f(v.Value)
}
