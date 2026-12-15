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
				_AppJsFuncFinished("%s", result, err);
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

func (a *App) jsFuncFinished(waiterId string, result any, err any) {
	if req, ok := a.frontendRequestMap.Get(waiterId); ok {
		req.result = result
		req.err = err
		req.waiter.Done()
	} else {
		e := fmt.Errorf(
			"jsFuncFinished was invoked with unknown waiter ID: %s",
			waiterId,
		)
		a.Error(e)
	}
}

func (a *App) setupFrontend() {
	a.frontendRequestMap = mutexmap.New[string, *frontendRequest]()

	e := a.webview.Bind("_AppJsFuncFinished", a.jsFuncFinished)
	a.Error(e)

	a.webview.Init(`_AppHandlers = new Map();`)

	a.webview.Init(`
		AppHandle = function(address, handler) {
			if (typeof handler !== "function") {
				throw new Error("Frontend handler must be a function: " + address);
			}

			if (_AppHandlers.has(address)) {
				throw new Error("Frontend handler already exists for address: " + address);
			}

			_AppHandlers.set(address, handler);
		}
	`)

	a.webview.Init(`
		AppUnhandle = function(address, handler) {
			_AppHandlers.delete(address);
		}
	`)

	a.webview.Init(`
		AppFrontendCall = function(address, ...args) {
			return _AppCallHandler(address, args);
		}
	`)

	a.webview.Init(`
		_AppCallHandler = function(address, args) {
			const handler = _AppHandlers.get(address);

			if (!handler) {
				throw new Error("No frontend handler at address: " + address);
			}

			return handler(...args);
		}
	`)
}
