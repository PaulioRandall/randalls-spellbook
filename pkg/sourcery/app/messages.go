package app

import (
	"errors"
	"fmt"
)

// MessageProcessor handles messages. Note that if messages
type MessageProcessor = func(MessageData) (any, error)

// MessageData provides access to message details.
type MessageData struct {
	address string
	args    []any
}

// MakeMessage returns a new message with the given address
// and args. Only useful for calling your own functions
// that implement [MessageProcessor].
func MakeMessage(address string, args ...any) MessageData {
	return MessageData{
		address,
		args,
	}
}

// Address returns the message's target address.
func (msg MessageData) Address() string {
	return msg.address
}

// Arg returns the argument at the given index. If the
// index is out of range or the arg can't be cast to T
// then T's zero value is retuned along with false.
func (msg MessageData) Arg[T any](idx int) (T, bool) {
	var zero T

	if idx >= len(msg.args) {
		return zero, false
	}

	v := msg.args[idx]
	arg, ok := v.(T)
	return arg, ok
}

// Message sends a synchronous message to the addressed
// message handler and returns the handlers's response.
func (a *App) Message(address string, args ...any) (any, error) {
	h, ok := a.messageHandlers[address]

	if !ok {
		return nil, errors.New("No message handler at address: " + address)
	}

	defer func() {
		if r := recover(); r != nil {
			e := fmt.Errorf("Panic from message handler with address '%s': %v", address, r)
			a.Error(e)
		}
	}()

	return h(MessageData{address, args})
}

// MessageResponse registers a message handler to an
// address. Panic ensues if the address is already taken.
func (a *App) MessageResponse(address string, handler MessageProcessor) {
	if handler == nil {
		panic("Message handler can't be nil, address: " + address)
	}

	if _, ok := a.messageHandlers[address]; ok {
		panic("Message handler already exists for address: " + address)
	}

	a.messageHandlers[address] = handler
}

// MessageUnresponse removes the messsage handler for the
// specified address.
func (a *App) MessageUnresponse(address string) {
	delete(a.messageHandlers, address)
}
