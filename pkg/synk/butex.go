package synk

import (
	"sync"
)

// Butex holds a condition (bool), embeds a Cutex, and
// provides supporting functions to ensure waiters only
// stop waiting on a true condition. Always use
// [NewTrueButex] or [NewFalseButex] to create new
// instances.
type Butex struct {
	Cutex
	condition bool
}

// NewTrueButex returns a new Butex where the condition is
// met, i.e. calling functions that wait will result in
// them passing through without waiting.
func NewTrueButex() *Butex {
	b := &Butex{condition: true}
	b.Cutex.Cond = sync.NewCond(&b.Cutex.Mutex)
	return b
}

// NewFalseButex returns a new Butex where the condition is
// unmet, i.e. calling functions that wait will result in
// waiting.
func NewFalseButex() *Butex {
	b := &Butex{condition: false}
	b.Cutex.Cond = sync.NewCond(&b.Cutex.Mutex)
	return b
}

// IsMet returns true if the condition is met.
func (b *Butex) IsMet() bool {
	b.Lock()
	defer b.Unlock()
	return b.condition
}

// Met sets the condition to true and calls Broadcast.
// Waiters that awake will now resume execution, i.e. not
// go back to waiting.
func (b *Butex) Met() {
	b.Lock()
	b.condition = true
	b.Unlock()
	b.Broadcast()
}

// Unmet sets the condition to false. Any waiters that
// awake will immediately go back to waiting.
func (b *Butex) Unmet() {
	b.Lock()
	defer b.Unlock()

	b.condition = false
}

// Wait guards the Cutex.Wait function preventing
// incoming processes from waiting if condition is met. If
// the condition is unmet then any waiters that awake will
// immediately go back to waiting. Requires the lock be
// held prior to calling and lock released after calling.
func (b *Butex) Wait() {
	for !b.condition {
		b.Cutex.Wait()
	}
}

// TryLockWait is convenience for try lock then wait if
// lock obtained. Requires the caller unlock.
func (b *Butex) TryLockWait() bool {
	if !b.TryLock() {
		return false
	}
	b.Wait()
	return true
}

// LockWait is convenience for lock then wait. Requires the
// caller unlock.
func (b *Butex) LockWait() {
	b.Lock()
	b.Wait()
}

// WaitUnlock is convenience for wait then unlock. It
// requires the lock be held before calling.
func (b *Butex) WaitUnlock() {
	defer b.Unlock()
	b.Wait()
}

// Update runs the passed function while holding the lock.
// The current condition is passed and result set as the
// new condition. Since the lock is held for the duration,
// calling receiving functions, from inside the passed
// function, that obtain or release the lock is not
// permitted.
func (b *Butex) Update(f func(met bool) bool) {
	b.Lock()
	defer b.Unlock()

	b.condition = f(b.condition)
}
