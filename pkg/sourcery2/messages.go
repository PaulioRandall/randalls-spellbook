package sourcery

// MessageHandler handles messages. Note that if messages
type MessageHandler = func(Message) (any, error)

// Message provides access to message details.
type Message struct {
	synced  bool
	address string
	args    []any
}

// Synced returns true if the message was sent
// synchronously. If false then avoid computing anything
// that is only to be returned.
func (msg Message) Synced() bool {
	return msg.synced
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

type messageBus struct {
	handlers map[string]MessageHandler
}

// newMessageBus returns a new message bus.
func newMessageBus() *messageBus {
	return &messageBus{
		handlers: map[string]MessageHandler{},
	}
}

// Preply registers a message handler to an address.
// Panic ensues if the address is already taken.
func (mb *messageBus) Preply(address string, handler MessageHandler) {
	if handler == nil {
		panic("Message handler can't be nil, address: " + address)
	}

	if _, ok := mb.handlers[address]; ok {
		panic("Message handler already exists for address: " + address)
	}

	mb.handlers[address] = handler
}

// Purify removes the messsage handler for the specified
// address.
func (mb *messageBus) Purify(address string) {
	delete(mb.handlers, address)
}

// Pend sends a synchronous message to the addressed
// message handler and returns the handlers's response.
// Panic ensues if no handler is registered at the address.
func (mb *messageBus) Pend(address string, args ...any) (any, error) {
	// TODO
	return nil, nil
}

// Post sends an a synchronous message to the addressed
// message handler. Panic ensues if no handler is
// registered at the address.
func (mb *messageBus) Post(address string, args ...any) {
	// TODO
}
