package jscaller

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"reflect"
	"time"

	"github.com/google/uuid"

	"github.com/PaulioRandall/randalls-spellbook/pkg/mutexmap"
)

// WebView functions needed.
type WebView interface {
	// Dispatch to dispatch Eval calls.
	Dispatch(f func())

	// Bind binds a function that is called with the result
	// of calling the user's fucntion.
	Bind(jsFuncName string, goFunc any) error

	// Init is used to setup a function that handles requests
	// for function calls and ensures results and errors are
	// returned.
	Init(js string)

	// Eval is used to register a function that calls the
	// user's requested function wrapped in a
	// try-catch-finally block.
	Eval(js string)
}

type callResult struct {
	val     any
	err     any
	handled bool
}

// JsCaller calls JS functions within a WebView instance.
type JsCaller struct {
	timeout    time.Duration
	webview    WebView
	inProgress *mutexmap.MutexMap[string, chan callResult]
}

// New returns a new JsCaller. Only call this function from
// the main WebView thread.
func New(webview WebView, timeout time.Duration) (*JsCaller, error) {
	jc := &JsCaller{
		timeout:    timeout,
		webview:    webview,
		inProgress: mutexmap.New[string, chan callResult](),
	}

	e := webview.Bind(
		"_jscaller_returnResult",
		jc.returnResult,
	)

	webview.Init(`
		function _jscaller_callFunc(func, args, callId) {
			let result = null;
			let err = null;

			try {
				result = window[func](...args);
			} catch (e) {
				console.error(e)
				err = e.name + ": " + e.message;
			} finally {
				_jscaller_returnResult(callId, result, err)
					.catch(console.error);
			}
		}
	`)

	return jc, e
}

// Call calls a global JavaScript function within the
// webview with the passed arguments. The error must always
// be checked as an error may occur due to timeout, an
// error thrown in the JS, or while parsing the result.
func (jc *JsCaller) Call[T any](funcName string, args ...any) (T, error) {
	callId := uuid.New().String()
	resultChan := make(chan callResult)
	jc.inProgress.Put(callId, resultChan)
	defer jc.inProgress.Delete(callId)

	jsonArgs, e := jsonifyArgs(args)
	if e != nil {
		var zero T
		return zero, e
	}

	time.AfterFunc(jc.timeout, func() {
		close(resultChan)
	})
	jc.sendToJs(funcName, jsonArgs, callId)
	result := <-resultChan

	if !result.handled {
		var zero T
		return zero, fmt.Errorf("Call to JS func '%s' timed out", funcName)
	}

	e = parseError(result.err)
	if e != nil {
		var zero T
		return zero, e
	}

	return parseValue[T](result.val)
}

// WaitForEmpty waits until no calls are in progress.
func (jc *JsCaller) WaitForEmpty() {
	jc.inProgress.WaitForEmpty()
}

func (jc *JsCaller) sendToJs(funcName, jsonArgs, callId string) {
	js := fmt.Sprintf(
		`_jscaller_callFunc(%q, JSON.parse(%q), %q)`,
		funcName,
		jsonArgs,
		callId,
	)

	jc.webview.Dispatch(func() {
		jc.webview.Eval(js)
	})
}

func (jc *JsCaller) returnResult(callId string, val, err any) {
	if resultChan, ok := jc.inProgress.Get(callId); ok {
		resultChan <- callResult{
			val:     val,
			err:     err,
			handled: true,
		}
		return
	}

	log.Printf(
		"_jscaller_returnResult was invoked with unknown caller ID: %s\n",
		callId,
	)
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

func parseError(err any) error {
	// Always check nil first!
	if err == nil {
		return nil
	}

	// Can we cast directly to error?
	if e, ok := err.(error); ok {
		return e
	}

	// What about to a string?
	if s, ok := err.(string); ok {
		return errors.New(s)
	}

	return errors.New("Could not convert JS error to Go error")
}

func parseValue[T any](v any) (T, error) {
	var zero T

	// Always check nil first!
	if v == nil {
		return zero, nil
	}

	expType := reflect.TypeOf(zero)
	actVal := reflect.ValueOf(v)

	if !actVal.CanConvert(expType) {
		return zero, fmt.Errorf(
			"Cannot convert JS call result %q to %q (T)",
			actVal.Type().Name(),
			expType.Name(),
		)
	}

	actVal = actVal.Convert(expType)
	result, _ := actVal.Interface().(T)
	return result, nil
}
