package app

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/PaulioRandall/randalls-spellbook/pkg/mutexmap"
)

type frontendRequest struct {
	waiter sync.WaitGroup
	result any
	err    any
}

func (req *frontendRequest) parseError() error {
	// Always check nil first!
	if req.err == nil {
		return nil
	}

	// Can we cast directly to error?
	if e, ok := req.err.(error); ok {
		return e
	}

	// What about to a string?
	if s, ok := req.err.(string); ok {
		return errors.New(s)
	}

	return errors.New("Could not convert JS error to Go error")
}

func (req *frontendRequest) getResult[T any]() (T, error) {
	var result T
	err := req.parseError()

	// Always check nil first!
	if req.result == nil {
		return result, err
	}

	// Can we convert it to T?
	if v, ok := req.result.(T); ok {
		return v, err
	}

	// If there is an error, doesn't matter convert failed.
	if err != nil {
		return result, err
	}

	err = errors.New("Could not convert JS result to T")
	return result, err
}

func (a *App) callJsFunc[T any](jsFunc string, args ...any) (T, error) {
	a.webviewLock.RLock()
	defer a.webviewLock.RUnlock()

	var zero T

	if a.webview == nil || a.frontendRequestMap == nil {
		return zero, errors.New(
			"JS function calling is only available when app is running",
		)
	}

	waiterId := uuid.New().String()
	req := &frontendRequest{}
	a.frontendRequestMap.Put(waiterId, req)

	jsonArgs, e := jsonifyArgs(args)
	if e != nil {
		return zero, e
	}

	// Perform the function call.
	js := fmt.Sprintf(`
		// Anon func keeps variables local.
		(() => {
			let result = null;
			let err = null;

			try {
				result = %s(...JSON.parse(%q));
			} catch (e) {
				console.error(e)
				err = e.name + ": " + e.message;
			} finally {
				_GoJsFuncCalled("%s", result, err);
			}
		})()
	`,
		jsFunc,
		jsonArgs,
		waiterId,
	)

	// Add first to avoid an waiter.Add/Done race.
	req.waiter.Add(1)
	a.webview.Eval(js)

	// Wait for the function to finish.
	req.waiter.Wait()

	// No longer need.
	a.frontendRequestMap.Delete(waiterId)

	return req.getResult[T]()
}

func jsonifyArgs(args []any) (string, error) {
	jsonByteArgs, e := json.Marshal(
		args,
		jsontext.EscapeForJS(true),
	)
	if e != nil {
		return "", fmt.Errorf("Unable to jsonify args: %w", e)
	}
	return string(jsonByteArgs), nil
}

func (a *App) frontendCalled(waiterId string, result any, err any) {
	if req, ok := a.frontendRequestMap.Get(waiterId); ok {
		req.result = result
		req.err = err
		req.waiter.Done()
	} else {
		e := fmt.Errorf(
			"frontendCalled was invoked with unknown waiter ID: %s",
			waiterId,
		)
		a.Error(e)
	}
}

// Frontend sends a synchronous message to the addressed
// frontend handler and returns its response.
func (a *App) Frontend[T any](address string, args ...any) (T, error) {
	return a.callJsFunc[T](
		"Go._callFrontendHandlers",
		address,
		args,
	)
}

func (a *App) setupFrontend() {
	a.frontendRequestMap = mutexmap.New[string, *frontendRequest]()

	e := a.webview.Bind("_GoJsFuncCalled", a.frontendCalled)
	a.Error(e)

	a.webview.Init(`Go._frontendHandlers = new Map();`)

	a.webview.Init(`
		Go.FrontendOn = function(address, handler) {
			if (typeof handler !== "function") {
				throw new Error("Frontend handler must be a function: " + address);
			}

			if (Go._frontendHandlers.has(address)) {
				throw new Error("Frontend handler already exists for address: " + address);
			}

			Go._frontendHandlers.set(address, handler);
		}
	`)

	a.webview.Init(`
		Go.FrontendOff = function(address, handler) {
			Go._frontendHandlers.delete(address);
		}
	`)

	a.webview.Init(`
		Go.Frontend = function(address, ...args) {
			return Go._callFrontendHandlers(address, args);
		}
	`)

	a.webview.Init(`
		Go._callFrontendHandlers = function(address, args) {
			const handler = Go._frontendHandlers.get(address);

			if (!handler) {
				throw new Error("No frontend handler at address: " + address);
			}

			return handler(...args);
		}
	`)
}
