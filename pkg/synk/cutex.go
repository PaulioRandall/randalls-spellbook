package synk

import (
	"sync"
)

// Cutex embeds a Mutex and a Cond pair from Go's
// standard sync package so supporting convenience
// functions can be provided. Cutex was created to minimise
// sync clutter. Always use [NewCutex] to create a new
// instance.
type Cutex struct {
	sync.Mutex
	*sync.Cond
}

// NewCutex returns a new Cutex.
func NewCutex() *Cutex {
	c := &Cutex{}
	c.Cond = sync.NewCond(&c.Mutex)
	return c
}

// TryLockWait is convenience for try lock then wait.
// Requires the caller unlock. False is returned if the
// trying the lock failed.
func (c *Cutex) TryLockWait() bool {
	if !c.TryLock() {
		return false
	}
	c.Wait()
	return true
}

// LockWait is convenience for lock then wait. Requires the
// caller unlock.
func (c *Cutex) LockWait() {
	c.Lock()
	c.Wait()
}

// WaitUnlock is convenience for wait then unlock. It
// requires the lock be held before calling.
func (c *Cutex) WaitUnlock() {
	defer c.Unlock()
	c.Wait()
}

// WaitFor blocks until condition returns true. Condition
// is called with the lock held.
func (c *Cutex) WaitFor(condition func() bool) {
	c.Lock()
	defer c.Unlock()
	for !condition() {
		c.Wait()
	}
}

// UnlockSignal is convenience for unlock then signal. It
// requires the lock be held before calling.
func (c *Cutex) UnlockSignal() {
	c.Unlock()
	c.Signal()
}

// UnlockBroadcast is convenience for unlock then
// broadcast. It requires the lock be held before
// calling.
func (c *Cutex) UnlockBroadcast() {
	c.Unlock()
	c.Broadcast()
}

// TryDoLocked is the same as [Cutex.DoLocked] except it
// returns immediately if the lock could not be obtained.
func (c *Cutex) TryDoLock(f func()) bool {
	if !c.TryLock() {
		return false
	}
	defer c.Unlock()

	f()
	return true
}

// DoLocked locks, runs the passed function, then unlocks.
// Since the lock is held for the duration, calling
// receiving functions, from inside the passed function,
// that obtain or release the lock is not permitted.
func (c *Cutex) DoLocked(f func()) {
	c.Lock()
	defer c.Unlock()

	f()
}

// DoUnlocked unlocks, runs the passed function, then
// relocks. It is not permitted to call receiving
// functions, from inside the passed function, that obtain
// or release the lock.
func (c *Cutex) DoUnlocked(f func()) {
	c.Unlock()
	defer c.Lock()

	f()
}
