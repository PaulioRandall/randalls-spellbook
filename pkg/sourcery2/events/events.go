package events

import (
	"fmt"
)

type listenerKey struct {
	nameSpace string
	eventType string
}

type listenerValue struct {
	listener         EventListener
	removeOnDispatch bool
}

// EventListener is registered through [On] and [Once] to
// receive events with a specific type.
type EventListener = func(Event)

// Event provides access to event information for event
// listeners.
type Event struct {
	eventType string
	args      []any
}

// NewEvent creates a event with the given type and
// arguments.
func NewEvent(eventType string, args ...any) Event {
	return Event{
		eventType,
		args,
	}
}

// Type returns the event's type.
func (ev Event) Type() string {
	return ev.eventType
}

// Arg returns the argument at the given index and true.
// Else nil is retuned with false. Use [EventArg] as a
// convenience for returning a typed value.
func (ev Event) Arg[T any](idx int) (T, bool) {
	var zero T

	if len(ev.args) >= idx {
		return zero, false
	}

	arg, ok := ev.args[idx].(T)
	if !ok {
		return zero, false
	}

	return arg, true
}

// EventBus provides management of events.
type EventBus struct {
	listeners map[listenerKey]listenerValue
	done      chan bool
	queue     chan Event
}

// NewEventBus returns a new event bus with the specified
// event queue channel size.
func NewEventBus(queueSize int) *EventBus {
	return &EventBus{
		listeners: map[listenerKey]listenerValue{},
		done:      make(chan bool),
		queue:     make(chan Event, queueSize),
	}
}

// On registers a listener for the specified nameSpace
// and eventType. Panic ensues if either nameSpace or
// eventType is empty or the combination of
// nameSpace and eventType is already assigned.
func (eb *EventBus) On(nameSpace, eventType string, listener EventListener) {
	eb.onEvent(nameSpace, eventType, listener, false)
}

// Once is the same as [On] except the listener is removed
// after the first dispatch, i.e. called only once.
func (eb *EventBus) Once(nameSpace, eventType string, listener EventListener) {
	eb.onEvent(nameSpace, eventType, listener, true)
}

func (eb *EventBus) onEvent(
	nameSpace, eventType string,
	listener EventListener,
	once bool,
) {
	if nameSpace == "" {
		panic("Event listener name space cannot be empty")
	}

	if eventType == "" {
		panic("Event listener event type cannot be empty")
	}

	key := listenerKey{
		nameSpace: nameSpace,
		eventType: eventType,
	}

	if _, ok := eb.listeners[key]; ok {
		err := fmt.Sprintf(
			"Event listener already exists for name space and event type combination: '%s' and '%s'",
			nameSpace,
			eventType,
		)
		panic(err)
	}

	eb.listeners[key] = listenerValue{
		listener:         listener,
		removeOnDispatch: once,
	}
}

// Off unregisters the listener with the specified
// nameSpace and eventType combination.
func (eb *EventBus) Off(nameSpace, eventType string) {
	if nameSpace == "" && eventType == "" {
		// Remove all entries.
		clear(eb.listeners)
		return
	}

	if nameSpace != "" && eventType != "" {
		// Remove specific entry.
		delete(eb.listeners, listenerKey{
			nameSpace,
			eventType,
		})
		return
	}

	if nameSpace == "" {
		// Remove eventType.
		for key := range eb.listeners {
			if key.eventType == eventType {
				delete(eb.listeners, key)
			}
		}
		return
	}

	// Remove nameSpace.
	for key := range eb.listeners {
		if key.nameSpace == nameSpace {
			delete(eb.listeners, key)
		}
	}
}

// Emit dispatches an event to all handlers registered to
// the eventType. Nothing happens if there are no handlers
// registered.
//
// The event system should be viewed as an independent
// system. It should be started on its own Go routine.
//
// Calling Emit adds a request to the dispatch queue then
// returns. The event system will process the queue in its
// own time dispatching the posted events to all handlers
// one-by-one. This means if an event handler posts an
// event it will not be dispatched until all handlers of
// the current event have been called.
//
// If any event handler panics then an event is dispatched
// with 'error' as the event type. Panicing while handling
// an 'error' typed event simple recovers, prints the
// recovery value, then continues on to the next handler.
// This avoids an infinite panic-recover loop.
func (eb *EventBus) Emit(eventType string, args ...any) {
	eb.queue <- NewEvent(eventType, args...)
}

// Start begins event processing and blocks until it is
// stopped.
func (eb *EventBus) Start() {
	for {
		select {
		case ev := <-eb.queue:
			eb.processEvent(ev)
		case <-eb.done:
			return
		}
	}
}

// Stop stops the processing of events from the queue and
// causes [EventBus.Start] to exit.
func (eb *EventBus) Stop() {
	close(eb.done)
}

func (eb *EventBus) processEvent(ev Event) {
	// TODO
}
