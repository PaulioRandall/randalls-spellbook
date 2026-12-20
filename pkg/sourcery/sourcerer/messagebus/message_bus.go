package messagebus

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/PaulioRandall/randalls-spellbook/pkg/mutexmap"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sin"
)

// TODO: Needs testing

var (
	// ErrNotFunc occurs when validation fails because the
	// passed value being validated is not a function.
	ErrNotFunc = sin.Template(
		"Expected a function but given %s",
	)

	// ErrTooManyOutputs occurs when validation fails because
	// the function has too many outputs.
	ErrTooManyOutputs = sin.Template(
		"Function has too many outputs: given %d but want either nothing, a value (T), an error (error), or a value then an error (T, error)",
	)

	// ErrOutputNotError occurs when validation fails because
	// the function's second output parameter is not an
	// error.
	ErrOutputNotError = sin.Template(
		"Expected an error as second output type but got %s",
	)

	// ErrBadJsonString occurs when attempting to parse
	// arguments provided as a JSON array but the JSON is
	// invalid.
	ErrBadJsonString = sin.Err(
		"Failed to parse JSON string",
	)

	// ErrArgMismatch occurs when the number of arguments
	// being set does not match the number of input
	// parameters the function expects.
	ErrArgMismatch = sin.Err(
		"Mismatch between expected and given arguments",
	)

	// ErrBadCast occurs when the generic type does not match
	// the type of the function's first return value.
	ErrBadCast = sin.Err(
		"Cannot cast return value to T",
	)
)

// WebView functions needed.
type WebView interface {
	Bind(jsFuncName string, goFunc any) error
}

// MessageBus provides synchronous one-to-one JS to Go
// communication.
type MessageBus struct {
	handlers *mutexmap.MutexMap[string, any]
}

// New returns a new message bus.
func New(webview WebView) (*MessageBus, error) {
	mb := &MessageBus{
		handlers: mutexmap.New[string, any](),
	}

	e := webview.Bind("AppRequest", mb.request)
	return mb, e
}

// Recieve registers a handler to an address. Panic ensues
// if the address is empty or already registered.
func (mb *MessageBus) Recieve(address string, handler any) {
	if address == "" {
		panic("Address can't be empty")
	}

	if _, ok := mb.handlers.Get(address); ok {
		panic("Address is already taken: " + address)
	}

	mb.handlers.Put(address, handler)
}

// Request sends a message to the given address, with the
// given args, and conver the result to T.
func (mb *MessageBus) Request[T any](address string, args ...any) (T, error) {
	vAny, e := mb.request(address, args...)
	if e != nil {
		var zero T
		return zero, e
	}

	if v, ok := any(vAny).(T); ok {
		return v, e
	}

	var zero T
	return zero, fmt.Errorf("Unable to convert message result to T")
}

// TODO: Need another func that accepts args as JSON
// string which we parse.

func (mb *MessageBus) request(address string, args ...any) (v any, e error) {
	fmt.Println("[Message] " + address)

	handler, ok := mb.handlers.Get(address)
	if !ok {
		return nil, errors.New("No message handler at address: " + address)
	}

	defer func() {
		if r := recover(); r != nil {
			e = fmt.Errorf("Panic from message handler with address '%s': %v", address, r)
		}
	}()

	argVals, e := parseArgs(handler, args)
	if e != nil {
		return nil, e
	}

	handlerVal := reflect.ValueOf(handler)
	vAny, e := callWithValues(handlerVal, argVals)
	if e != nil {
		return nil, e
	}

	if vAny == nil {
		return nil, nil
	}

	return vAny, e
}

func validateFunction(f any) error {
	typ := reflect.TypeOf(f)

	if typ.Kind() != reflect.Func {
		return ErrNotFunc.Fmt(typ.Kind())
	}

	if typ.NumOut() < 2 {
		return nil
	}

	if typ.NumOut() > 2 {
		return ErrTooManyOutputs.Fmt(typ.NumOut())
	}

	errType := typ.Out(1)
	if errType.Name() != "error" {
		return ErrOutputNotError.Fmt(errType.Name())
	}

	return nil
}

func parseArgs(f any, args []any) ([]reflect.Value, error) {
	typ := reflect.TypeOf(f)

	e := validateArgsLength(typ, len(args))
	if e != nil {
		return nil, ErrArgMismatch.Wrap(e)
	}

	if len(args) == 0 {
		return nil, nil
	}

	argVals := make([]reflect.Value, len(args))
	for i, arg := range args {
		argVals[i] = reflect.ValueOf(arg)
	}

	return argVals, nil
}

func validateArgsLength(typ reflect.Type, size int) error {
	if !typ.IsVariadic() && size != typ.NumIn() {
		return sin.Fmt(
			"Expected %d arguments, given %d",
			typ.NumIn(),
			size,
		)
	}

	if typ.IsVariadic() && size < typ.NumIn()-1 {
		return sin.Fmt(
			"Expected %d or more arguments, given %d",
			typ.NumIn(),
			size,
		)
	}

	return nil
}

/*
func parseJsonMessages(

	funcTyp reflect.Type,
	jsonArgs []json.RawMessage,

	) ([]reflect.Value, error) {
		args := make([]reflect.Value, len(jsonArgs))

		for i, arg := range jsonArgs {
			val := createPointerValueToParam(funcTyp, i)

			e := json.Unmarshal(arg, val.Interface())
			if e == nil {
				// Elem() because we're using ValueOf pointer.
				args[i] = val.Elem()
				continue
			}

			return nil, sin.Fmt(
				"JSON array argument index %d",
				i,
			).Wrap(e)
		}

		return args, nil
	}

func createPointerValueToParam(

	funcTyp reflect.Type,
	idx int,

	) reflect.Value {
		lastParamIdx := funcTyp.NumIn() - 1
		var paramTyp reflect.Type

		if funcTyp.IsVariadic() && idx >= lastParamIdx {
			paramTyp = funcTyp.In(lastParamIdx).Elem()
		} else {
			paramTyp = funcTyp.In(idx)
		}

		return reflect.New(paramTyp)
	}
*/
func callWithValues(
	f reflect.Value,
	args []reflect.Value,
) (v any, e error) {
	res := f.Call(args)

	switch len(res) {
	case 0:
		// Skip
	case 1:
		v = res[0].Interface()
		if err, ok := v.(error); ok {
			v, e = err, err
		}
	case 2:
		v = res[0].Interface()
		if err := res[1].Interface(); err != nil {
			e = err.(error)
		}
	default:
		panic("Unreachable code.")
	}

	return v, e
}
