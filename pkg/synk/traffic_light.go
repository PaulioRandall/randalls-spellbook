package synk

import (
	"sync"
)

// TrafficLight is used for goroutine traffic signalling.
// It can be either red or green. It does not provide
// resource locking or mutually exclusive sync features.
// Always use [NewTrafficLight] to create a new instance.
//
// TrafficLight is usually only useful when used with
// [TrafficControl]. A paired chan struct{} and bool flag
// can achieve the same thing, however, TrafficLight is
// more concise, more readable, less error prone, can be
// reset easily, and much easier to pass around (the pain
// caused by passing channels around as pointers so they
// can be "reset" is why this tool exists).
//
// But if you don't need to check state (only receive a
// signal to stop waiting) then I recommend using a simple
// chan struct{} instead.
type TrafficLight struct {
	mutex   sync.RWMutex
	done    chan struct{}
	isGreen bool // If not green, then red
}

// NewTrafficLight returns a new red traffic light.
func NewTrafficLight() *TrafficLight {
	return &TrafficLight{
		done:    make(chan struct{}),
		isGreen: false,
	}
}

// IsGreen returns true if the light is currently green.
func (tl *TrafficLight) IsGreen() bool {
	tl.mutex.RLock()
	defer tl.mutex.RUnlock()
	return tl.isGreen
}

// IsRed returns true if the light is currently red.
func (tl *TrafficLight) IsRed() bool {
	tl.mutex.RLock()
	defer tl.mutex.RUnlock()
	return !tl.isGreen
}

// Set sets the light to green if not green and passed
// true. The light is set to red if not red and passed
// false.
func (tl *TrafficLight) Set(wantGreen bool) *TrafficLight {
	tl.mutex.Lock()
	defer tl.mutex.Unlock()

	if !tl.isGreen && wantGreen {
		tl.isGreen = true
		close(tl.done)
		return tl
	}

	if tl.isGreen && !wantGreen {
		tl.done = make(chan struct{})
		tl.isGreen = false
	}

	return tl
}

// SetGreen sets the light to green if it's red.
func (tl *TrafficLight) SetGreen() *TrafficLight {
	return tl.Set(true)
}

// SetRed sets the light to red if it's green.
func (tl *TrafficLight) SetRed() *TrafficLight {
	return tl.Set(false)
}

// Green returns the light's done channel which is closed
// when the light is set to green (it may be closed
// already). Don't ccache the channel since a new channel
// will be created when the light switches from green to
// red.
func (tl *TrafficLight) Green() <-chan struct{} {
	tl.mutex.RLock()
	defer tl.mutex.RUnlock()
	return tl.done
}

// WaitForGreen suspends execution until the light
// becomes green. Does nothing if already green. Use
// [TrafficLight.Green] to get a channel usable within
// Go's select block.
func (tl *TrafficLight) WaitForGreen() *TrafficLight {
	<-tl.Green()
	return tl
}
