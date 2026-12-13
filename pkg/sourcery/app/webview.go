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

type jsFuncRequest struct {
	waiter sync.WaitGroup
	result any
	err    any
}

func (req *jsFuncRequest) parseError() error {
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

func (req *jsFuncRequest) getResult[T any]() (T, error) {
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

func (a *App) initJsFuncCaller() {
	a.jsFuncRequestMap = mutexmap.New[string, *jsFuncRequest]()
	a.webview.Bind("_GoJsFuncCalled", a.jsFuncCalled)
}

func (a *App) callJsFunc[T any](jsFunc string, args ...any) (T, error) {
	a.webviewLock.RLock()
	defer a.webviewLock.RUnlock()

	var zero T

	if a.webview == nil || a.jsFuncRequestMap == nil {
		return zero, errors.New(
			"JS function calling is only available when app is running",
		)
	}

	waiterId := uuid.New().String()
	req := &jsFuncRequest{}
	a.jsFuncRequestMap.Put(waiterId, req)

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
	a.jsFuncRequestMap.Delete(waiterId)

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

func (a *App) jsFuncCalled(waiterId string, result any, err any) {
	if req, ok := a.jsFuncRequestMap.Get(waiterId); ok {
		req.result = result
		req.err = err
		req.waiter.Done()
	} else {
		e := fmt.Errorf(
			"jsFuncCalled was invoked with unknown waiter ID: %s",
			waiterId,
		)
		a.Error(e)
	}
}
