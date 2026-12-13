package app

import (
	"errors"
	"fmt"
	"log"
)

// Backend sends a synchronous message to the addressed
// backend handler and returns its response.
func (a *App) Backend[T any](address string, args ...any) (v T, e error) {
	if a.debug {
		log.Printf("[Sourcery:backend] '%s'\n", address)
	}

	var zero T
	h, ok := a.backendHandlers[address]

	if !ok {
		return zero, errors.New("No backend handler at address: " + address)
	}

	defer func() {
		if r := recover(); r != nil {
			e := fmt.Errorf("Panic from backend handler with address '%s': %v", address, r)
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
		e = fmt.Errorf("Unable to convert backend result to T")
	}

	return
}

// BackendOn registers a backend handler to an
// address. Panic ensues if the address is already taken.
func (a *App) BackendOn(address string, handler any) {
	if e := validateFunction(handler); e != nil {
		panic(e)
	}

	if _, ok := a.backendHandlers[address]; ok {
		panic("Backend handler already exists for address: " + address)
	}

	a.backendHandlers[address] = handler
}

// BackendOff removes the messsage handler for the
// specified address.
func (a *App) BackendOff(address string) {
	delete(a.backendHandlers, address)
}

func (a *App) setupBackend() {
	e := a.webview.Bind("_GoBackend", func(address string, args ...any) (any, error) {
		return a.Backend[any](address, args...)
	})
	a.Error(e)
	a.webview.Init(`Go.Backend = _GoBackend;`)
}
