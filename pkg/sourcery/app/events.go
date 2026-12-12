package app

import (
	"fmt"
	"sync"
)

// TODO: EventLayLow() that waits for the event queue to
//       become empty.
// TODO: EventAwait(...) that fires an event and suspends
//       execution until the event has been handled.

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
type EventListener = func(EventData)

// EventData provides access to event information for event
// listeners.
type EventData struct {
	eventType string
	args      []any
}

// MakeEvent returns a new event with the given event type
// and args. Only useful for calling your own functions
// that implement [EventListener].
func MakeEvent(eventType string, args ...any) EventData {
	return EventData{
		eventType,
		args,
	}
}

// Type returns the event's type.
func (ev EventData) Type() string {
	return ev.eventType
}

// Arg returns the argument at the given index and true.
// Else nil is retuned with false. Use [EventArg] as a
// convenience for returning a typed value.
func (ev EventData) Arg[T any](idx int) (T, bool) {
	var zero T

	if idx >= len(ev.args) {
		return zero, false
	}

	arg, ok := ev.args[idx].(T)
	if !ok {
		return zero, false
	}

	return arg, true
}

// Event dispatches an event to all listeners, in the
// order they were registered, for the eventType. Nothing
// happens if there are no handlers registered.
//
// Calling Offer adds a request to the event queue then
// returns. The event bus will process the queue in its
// own time. Each listener for each posted event is run in
// its own goroutine. The event bus waits for all
// goroutines to terminate before processing the next
// event. This minimises the need for synchronisation
// within listeners. It means listeners should not perform
// long running activities as it will block event
// processing.
func (a *App) Event(eventType string, args ...any) {
	a.eventQueue.Push(EventData{
		eventType,
		args,
	})
}

// Off unregisters a event listener with the specified
// nameSpace and eventType combination.
func (a *App) EventOff(nameSpace, eventType string) {
	if nameSpace == "" && eventType == "" {
		// Remove all entries.
		clear(a.eventListeners)
		return
	}

	if nameSpace != "" && eventType != "" {
		// Remove specific entry.
		delete(a.eventListeners, listenerKey{
			nameSpace,
			eventType,
		})
		return
	}

	if nameSpace == "" {
		// Remove eventType.
		for key := range a.eventListeners {
			if key.eventType == eventType {
				delete(a.eventListeners, key)
			}
		}
		return
	}

	// Remove nameSpace.
	for key := range a.eventListeners {
		if key.nameSpace == nameSpace {
			delete(a.eventListeners, key)
		}
	}
}

// EventOn registers an event listener for the specified
// nameSpace and eventType. Panic ensues if either
// nameSpace or eventType is empty or the combination of
// nameSpace and eventType is already assigned.
func (a *App) EventOn(nameSpace, eventType string, listener EventListener) {
	a.onEvent(nameSpace, eventType, listener, false)
}

// Once is the same as [On] except the listener is removed
// after the first dispatch, i.e. called only once.
func (a *App) EventOnce(nameSpace, eventType string, listener EventListener) {
	a.onEvent(nameSpace, eventType, listener, true)
}

func (a *App) onEvent(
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

	if _, ok := a.eventListeners[key]; ok {
		err := fmt.Sprintf(
			"Event listener already exists for name space and event type combination: '%s' and '%s'",
			nameSpace,
			eventType,
		)
		panic(err)
	}

	a.eventListeners[key] = listenerValue{
		listener:         listener,
		removeOnDispatch: once,
	}
}

// processEvent is called automatically by eventQueue when
// items are pushed on.
func (a *App) processEvent(ev EventData) {
	// TODO: Call JS event listeners
	// There's no sync webview call. We may have to:
	// 1. call Eval()
	// 2. call wg.Add(1) - wg will need to be moved to the App
	// 3. then Eval() calls the JS event handlers
	// 4. await all handlers
	// 5. Eval() finally calls a bound function that performs
	// wg.Done() - use JS try-catch-finally block

	var wg sync.WaitGroup

	for key, value := range a.eventListeners {
		if key.eventType != ev.eventType {
			continue
		}

		wg.Go(func() {
			a.callEventListener(key, value, ev)
		})
	}

	wg.Wait()
}

func (a *App) callEventListener(
	key listenerKey,
	value listenerValue,
	ev EventData,
) {
	defer func() {
		if r := recover(); r != nil {
			e := fmt.Errorf(
				"Panic from event listener with namespace '%s' and event type '%s': %v",
				key.nameSpace,
				key.eventType,
				r,
			)
			a.Error(e)
		}

		if value.removeOnDispatch {
			delete(a.eventListeners, key)
		}
	}()

	value.listener(ev)
}
