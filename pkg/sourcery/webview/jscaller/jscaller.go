package jscaller

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/PaulioRandall/randalls-spellbook/pkg/mutexmap"
	"github.com/PaulioRandall/randalls-spellbook/pkg/trafficlights"
)

// TODO: Needs testing

type WebView interface {
	Bind(jsName string, goFunc any) error
	Eval(js string)
}

type jsCall struct {
	val chan any
	err chan any
}

var (
	mutex         sync.RWMutex
	exitSignal    = trafficlights.NewSignalHead()
	optionTimeout = time.Second
	webview       WebView
	inProgress    *mutexmap.MutexMap[string, *jsCall]
)

func Setup(wv WebView) error {
	webview = wv
	inProgress = mutexmap.New[string, *jsCall]()
	return webview.Bind("_CallJsReturn", callJsReturn)
}

func Destroy() {
	mutex.Lock()
	defer mutex.Unlock()

	exitSignal.SetGreen()
	webview = nil
	inProgress = nil
}

// OptionTimeout sets JS function caller timeout. Does
// nothing if the webview is already started. Defaults to
// one second. To avoid long sync delays, the timeout will
// be set by a separate goroutine and will occur once any
// in-progress calls finish. New calls will be delayed
// until the timeout is set.
func OptionTimeout(timeout time.Duration) {
	go func() {
		mutex.Lock()
		defer mutex.Unlock()

		optionTimeout = timeout
	}()
}

// Call calls a global JavaScript function within the
// webview with the passed arguments. The error must always
// be checked as an error may occur due to timeout, an
// error thrown in the JS, or while parsing the result.
func Call[T any](funcName string, args ...any) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if exitSignal.IsGreen() {
		var zero T
		return zero, errors.New("JS caller destroyed")
	}

	callId := uuid.New().String()
	call := &jsCall{}
	inProgress.Put(callId, call)

	defer inProgress.Delete(callId)

	jsonArgs, e := jsonifyArgs(args)
	if e != nil {
		var zero T
		return zero, e
	}

	signal := trafficlights.NewSignalHead().SetGreen()
	time.AfterFunc(optionTimeout, func() {
		signal.SetRed()
		close(call.err)
		close(call.val)
	})

	sendToJs(funcName, jsonArgs, callId)
	err := <-call.err
	val := <-call.val

	if signal.IsRed() {
		var zero T
		return zero, fmt.Errorf("Call to JS func '%s' timed out", funcName)
	}

	e = parseError(err)
	if e != nil {
		var zero T
		return zero, e
	}

	return parseValue[T](val)
}

func sendToJs(funcName, jsonArgs, callId string) {
	js := fmt.Sprintf(`
		(() => {
			let result = null;
			let err = null;

			try {
				result = %s(...JSON.parse(%q));
			} catch (e) {
				console.error(e)
				err = e.name + ": " + e.message;
			} finally {
				_CallJsReturn("%s", result, err);
			}
		})()
	`,
		funcName,
		jsonArgs,
		callId,
	)

	webview.Eval(js)
}

func callJsReturn(jsCallId string, val, err any) {
	if call, ok := inProgress.Get(jsCallId); ok {
		call.err <- err
		call.val <- val
		return
	}

	log.Printf(
		"_CallJsReturn was invoked with unknown caller ID: %s\n",
		jsCallId,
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

	// Can we convert it to T?
	if v, ok := v.(T); ok {
		return v, nil
	}

	e := errors.New("Could not convert JS result to T")
	return zero, e
}

func WaitForExit() {
	exitSignal.WaitForGreen()
}
