package webview

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	engine "github.com/PaulioRandall/go-webview"

	"github.com/PaulioRandall/randalls-spellbook/pkg/mutexmap"
	"github.com/PaulioRandall/randalls-spellbook/pkg/trafficlights"
)

type jsCall struct {
	val chan any
	err chan any
}

type jsFuncCaller struct {
	webview    engine.WebView
	timeout    time.Duration
	inProgress *mutexmap.MutexMap[string, *jsCall]
}

func newJsFuncCaller(webview engine.WebView, timeout time.Duration) (*jsFuncCaller, error) {
	caller := &jsFuncCaller{
		webview:    webview,
		timeout:    timeout,
		inProgress: mutexmap.New[string, *jsCall](),
	}

	e := webview.Bind("_CallJsReturn", caller.callJsReturn)
	if e != nil {
		return nil, e
	}
	return caller, nil
}

func (caller *jsFuncCaller) Call[T any](
	funcName string,
	args ...any,
) (T, error) {
	callId := uuid.New().String()
	call := &jsCall{}
	caller.inProgress.Put(callId, call)

	defer caller.inProgress.Delete(callId)

	jsonArgs, e := jsonifyArgs(args)
	if e != nil {
		var zero T
		return zero, e
	}

	signal := trafficlights.NewSignalHead().SetGreen()
	time.AfterFunc(caller.timeout, func() {
		signal.SetRed()
		close(call.err)
		close(call.val)
	})

	caller.sendToJs(funcName, jsonArgs, callId)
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

func (caller *jsFuncCaller) sendToJs(
	funcName, jsonArgs, callId string,
) {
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

	caller.webview.Eval(js)
}

func (caller *jsFuncCaller) callJsReturn(
	jsCallId string,
	val, err any,
) {
	if call, ok := caller.inProgress.Get(jsCallId); ok {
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
