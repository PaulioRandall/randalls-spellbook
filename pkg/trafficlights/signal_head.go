package trafficlights

import (
	"sync"
)

// TODO: Needs testing.

// SignalHead is used for goroutine traffic signalling.
// It's a single traffic light which can be red or green.
// SignalHead is synchronised on write only.
//
// SignalHead is usually only useful when used with
// [SignalSet]. A simple bool channel and paired flag can
// achieve the same thing, however, SignalHead produces
// more concise, readable, less error prone, and much
// easier to pass around. But if you don't need to check
// signal state (only receive a signal to stop waiting)
// then I recommend using a simple bool channel instead.
type SignalHead struct {
	mutex   sync.Mutex
	done    chan bool
	isGreen bool // If not green, then red
}

// NewSignalHead returns a new signal head set to red.
func NewSignalHead() *SignalHead {
	return &SignalHead{
		done:    make(chan bool),
		isGreen: false,
	}
}

// IsGreen returns true if the signal head is currently
// green.
func (sh *SignalHead) IsGreen() bool {
	return sh.isGreen
}

// IsRed returns true if the signal head is currently
// red.
func (sh *SignalHead) IsRed() bool {
	return !sh.isGreen
}

// Set sets the signal head to green if passed true, else
// set to false.
func (sh *SignalHead) Set(wantGreen bool) *SignalHead {
	sh.mutex.Lock()
	defer sh.mutex.Unlock()

	if !sh.isGreen && wantGreen {
		sh.isGreen = true
		close(sh.done)
	}

	if sh.isGreen && !wantGreen {
		sh.done = make(chan bool)
		sh.isGreen = false
	}

	return sh
}

// SetGreen sets the signal head to green if it's red.
func (sh *SignalHead) SetGreen() *SignalHead {
	return sh.Set(true)
}

// SetRed sets the signal head to red if it's red.
func (sh *SignalHead) SetRed() *SignalHead {
	return sh.Set(false)
}

// WaitForGreen suspends execution until the signal head
// becomes green. Does nothing if already green.
func (sh *SignalHead) WaitForGreen() *SignalHead {
	<-sh.done
	return sh
}
