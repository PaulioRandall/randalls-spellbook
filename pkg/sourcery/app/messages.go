package app

import (
	"errors"
	"fmt"
	"log"
)

// Message sends a synchronous message to the addressed
// message handler and returns the handlers's response.
func (a *App) Message[T any](address string, args ...any) (v T, e error) {
	if a.debug {
		log.Printf("[Sourcery] Message: '%s'\n", address)
	}

	var zero T
	h, ok := a.messageHandlers[address]

	if !ok {
		return zero, errors.New("No message handler at address: " + address)
	}

	defer func() {
		if r := recover(); r != nil {
			e := fmt.Errorf("Panic from message handler with address '%s': %v", address, r)
			a.Error(e)
		}
	}()

	vAny, e := call(h, args)
	if e != nil {
		return zero, e
	}

	if vAny == nil {
		return zero, nil
	}

	if v, ok = any(vAny).(T); !ok {
		e = fmt.Errorf("Unable to cast message result to T")
	}

	return
}

// MessageOn registers a message handler to an
// address. Panic ensues if the address is already taken.
func (a *App) MessageOn(address string, handler any) {
	if e := validateFunction(handler); e != nil {
		panic(e)
	}

	if _, ok := a.messageHandlers[address]; ok {
		panic("Message handler already exists for address: " + address)
	}

	a.messageHandlers[address] = handler
}

// MessageOff removes the messsage handler for the
// specified address.
func (a *App) MessageOff(address string) {
	delete(a.messageHandlers, address)
}
