package synk

import (
	"sync"
)

// TrafficLight is used for goroutine traffic signalling.
// It can be either red or green. It does not provide
// resource locking or mutually exclusive sync features.
//
// TrafficLight is usually only useful when used with
// [TrafficControl]. A simple bool channel and paired flag
// can achieve the same thing, however, TrafficLight is
// more concise, more readable, less error prone, and much
// easier to pass around. But if you don't need to check
// signal state (only receive a signal to stop waiting)
// then I recommend using a simple bool channel instead.
type TrafficLight struct {
	mutex   sync.RWMutex
	done    chan bool
	isGreen bool // If not green, then red
}

// NewTrafficLight returns a new red traffic light.
func NewTrafficLight() *TrafficLight {
	return &TrafficLight{
		done:    make(chan bool),
		isGreen: false,
	}
}

// IsGreen returns true if the signal head is currently
// green.
func (tl *TrafficLight) IsGreen() bool {
	tl.mutex.RLock()
	defer tl.mutex.RUnlock()
	return tl.isGreen
}

// IsRed returns true if the signal head is currently
// red.
func (tl *TrafficLight) IsRed() bool {
	tl.mutex.RLock()
	defer tl.mutex.RUnlock()
	return !tl.isGreen
}

// Set sets the signal head to green if passed true, else
// set to false.
func (tl *TrafficLight) Set(wantGreen bool) *TrafficLight {
	tl.mutex.Lock()
	defer tl.mutex.Unlock()

	if !tl.isGreen && wantGreen {
		tl.isGreen = true
		close(tl.done)
	}

	if tl.isGreen && !wantGreen {
		tl.done = make(chan bool)
		tl.isGreen = false
	}

	return tl
}

// SetGreen sets the signal head to green if it's red.
func (tl *TrafficLight) SetGreen() *TrafficLight {
	return tl.Set(true)
}

// SetRed sets the signal head to red if it's red.
func (tl *TrafficLight) SetRed() *TrafficLight {
	return tl.Set(false)
}

// WaitForGreen suspends execution until the signal head
// becomes green. Does nothing if already green.
func (tl *TrafficLight) WaitForGreen() *TrafficLight {
	tl.mutex.RLock()
	done := tl.done
	tl.mutex.RUnlock()

	<-done
	return tl
}
