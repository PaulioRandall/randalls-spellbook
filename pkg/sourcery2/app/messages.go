package app

import (
	"errors"
	"fmt"
)

// MessageHandler handles messages. Note that if messages
type MessageHandler = func(Message) (any, error)

// Message provides access to message details.
type Message struct {
	address string
	args    []any
}

// MakeMessage returns a new message with the given address
// and args. Only useful for calling your own functions
// that implement [MessageHandler].
func MakeMessage(address string, args ...any) Message {
	return Message{
		address,
		args,
	}
}

// Address returns the message's target address.
func (msg Message) Address() string {
	return msg.address
}

// Arg returns the argument at the given index. If the
// index is out of range or the arg can't be cast to T
// then T's zero value is retuned along with false.
func (msg Message) Arg[T any](idx int) (T, bool) {
	var zero T

	if idx >= len(msg.args) {
		return zero, false
	}

	v := msg.args[idx]
	arg, ok := v.(T)
	return arg, ok
}

// Respond registers a message handler to an address.
// Panic ensues if the address is already taken.
func (a *App) Respond(address string, handler MessageHandler) {
	if handler == nil {
		panic("Message handler can't be nil, address: " + address)
	}

	if _, ok := a.messageHandlers[address]; ok {
		panic("Message handler already exists for address: " + address)
	}

	a.messageHandlers[address] = handler
}

// Resign removes the messsage handler for the specified
// address.
func (a *App) Resign(address string) {
	delete(a.messageHandlers, address)
}

// Request sends a synchronous message to the addressed
// message handler and returns the handlers's response.
func (a *App) Request(address string, args ...any) (any, error) {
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

	return h(Message{address, args})
}
