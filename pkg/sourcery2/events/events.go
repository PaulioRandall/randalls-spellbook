package events

import (
	"fmt"
)

// TODO: Needs mutex?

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

// TODO: Combine EventArg into Event.Arg

// Arg returns the argument at the given index and true.
// Else nil is retuned with false. Use [EventArg] as a
// convenience for returning a typed value.
func (ev Event) Arg(idx int) (any, bool) {
	if len(ev.args) >= idx {
		return nil, false
	}
	return ev.args[idx], true
}

// EventArg returns the argument at the given index and
// true if the event contains an argument, else T's zero
// value is retuned with false.
func EventArg[T any](ev Event, idx int) (T, bool) {
	var zero T

	v, ok := ev.Arg(idx)
	if !ok {
		return zero, false
	}

	arg, ok := v.(T)
	if !ok {
		return zero, false
	}

	return arg, true
}

// EventBus provides management of events.
type EventBus struct {
	started   bool
	stopped   bool
	listeners map[listenerKey]listenerValue
	quit      chan bool
	queue     chan Event
}

// NewEventBus returns a new event bus with event queue
// size of 8.
func NewEventBus() *EventBus {
	return &EventBus{
		listeners: map[listenerKey]listenerValue{},
		quit:      make(chan bool),
		queue:     make(chan Event, 8),
	}
}

func (eb *EventBus) panicIfNotStarted() {
	if !eb.started {
		panic("Can't do that until started")
	}
}

func (eb *EventBus) panicIfStarted() {
	if eb.started {
		panic("Can't do that after being started")
	}
}

func (eb *EventBus) panicIfStopped() {
	if eb.stopped {
		panic("Can't do that after being stopped")
	}
}

// SetQueueSize sets the buffer size for the event queue.
// Default size is 8. If you notice calls to [Post] are
// blocking then try doubling the buffer size, or
// redesigning your app.
func (eb *EventBus) SetQueueSize(size int) {
	eb.panicIfStarted()
	eb.panicIfStopped()
	eb.queue = make(chan Event, size)
}

// Start beings event processing and blocks until it is
// stopped. Panic will ensue if a configuration function is
// called after starting.
func (eb *EventBus) Start() {
	eb.panicIfStarted()
	eb.panicIfStopped()
	eb.started = true

	for {
		select {
		case ev := <-eb.queue:
			eb.processEvent(ev)
		case <-eb.quit:
			return
		}
	}
}

// Stop terminates the eventor. If the eventor has already
// stopped then nothing happens. Panic ensues if the
// eventor hasn't been started yet. On termination, any
// queued events will be disgarded but the current event
// will continue being processed.
func (eb *EventBus) Stop() {
	eb.panicIfNotStarted()

	if eb.stopped {
		return
	}

	eb.stopped = true
	eb.quit <- true
}

// On registers a listener for the specified nameSpace
// and eventType. Panic ensues if either nameSpace or
// eventType is empty or the combination of
// nameSpace and eventType is already assigned.
func (eb *EventBus) On(nameSpace, eventType string, listener EventListener) {
	eb.panicIfStopped()
	eb.onEvent(nameSpace, eventType, listener, false)
}

// Once is the same as [On] except the listener is removed
// after the first dispatch, i.e. called only once.
func (eb *EventBus) Once(nameSpace, eventType string, listener EventListener) {
	eb.panicIfStopped()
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
	eb.panicIfStopped()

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

// Post dispatches an event to all handlers registered to
// the eventType. Nothing happens if there are no handlers
// registered.
//
// The event system should be viewed as an independent
// system. It should be started on its own Go routine.
//
// Calling Post adds a request to the dispatch queue then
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
func (eb *EventBus) Post(eventType string, args ...any) {
	eb.panicIfStopped()
	eb.queue <- NewEvent(eventType, args...)
}

func (eb *EventBus) processEvent(ev Event) {
	// TODO
}
