package app

import (
	"errors"
	"fmt"
	"log"
)

// FrontendCall sends a synchronous message to the
// addressed frontend handler and returns its response.
func (a *App) FrontendCall[T any](address string, args ...any) (T, error) {
	return a.callJsFunc[T](
		"_AppCallHandler",
		address,
		args,
	)
}

// BackendCall sends a synchronous message to the
// addressed backend handler and returns its response.
func (a *App) BackendCall[T any](address string, args ...any) (v T, e error) {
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

// BackendHandle registers a backend handler to an
// address. Panic ensues if the address is already taken.
func (a *App) BackendHandle(address string, handler any) {
	if e := validateFunction(handler); e != nil {
		panic(e)
	}

	if _, ok := a.backendHandlers[address]; ok {
		panic("Backend handler already exists for address: " + address)
	}

	a.backendHandlers[address] = handler
}

// BackendUnhandle removes the messsage handler for the
// specified address.
func (a *App) BackendUnhandle(address string) {
	delete(a.backendHandlers, address)
}

func (a *App) setupBackend() {
	e := a.webview.Bind("AppBackendCall", func(address string, args ...any) (any, error) {
		return a.BackendCall[any](address, args...)
	})
	a.Error(e)
}
