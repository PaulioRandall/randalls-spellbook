package app

import (
	"fmt"
)

// TODO: Could revert to EventData object but pass args as
// key value pairs. Map could be cleaner.

// TODO: Or only allow a single arg. This arg would usually
// be an object. Then the user only has to cast once.
// No need for an EventData object, every event listener
// must have either 0, 1, or 2 parameters. Make a bespoke
// dynamic func caller.

// TODO: Or event listeners must have 2 arguments, the
// eventType (string) and args ([]any)

type listenerKey struct {
	nameSpace string
	eventType string
}

type listenerValue struct {
	listener         any
	removeOnDispatch bool
}

type eventEntry struct {
	eventType string
	args      []any
}

// Event dispatches an event to all listeners, in the
// order they were registered, for the eventType. Nothing
// happens if there are no handlers registered.
//
// Calling Event adds a request to the event queue then
// returns. The event bus will process the queue in its
// own time. A single goroutine processes the event queue
// so events and listeners are called sequentially. For
// this reason, listeners must be short and sweet (no
// difference to other frameworks and languages). Listeners
// should fire off their own goroutines if they have long
// running activities.
func (a *App) Event(eventType string, args ...any) {
	a.eventQueue.Push(eventEntry{
		eventType,
		args,
	})
}

// EventAwait dispatches an event (see [App.Event]) if
// eventType is not empty, but execution is suspended
// until the event has been handled. If eventType is empty
// then no event is queued and execution is suspended until
// the whole event queue is empty. The latter case is
// useful on app exit when you want to ensure all exit
// related events have finished.
func (a *App) EventAwait(eventType string, args ...any) {
	if eventType == "" {
		a.eventQueue.Wait()
		return
	}

	a.eventQueue.Await(eventEntry{
		eventType,
		args,
	})
}

// Off unregisters a event listener with the specified
// nameSpace and eventType combination.
func (a *App) EventOff(nameSpace, eventType string) {
	// Remove all entries.
	if nameSpace == "" && eventType == "" {
		clear(a.eventListeners)
		return
	}

	// Remove specific entry.
	if nameSpace != "" && eventType != "" {
		delete(a.eventListeners, listenerKey{
			nameSpace,
			eventType,
		})
		return
	}

	// Remove eventType.
	if nameSpace == "" {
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
func (a *App) EventOn(nameSpace, eventType string, listener any) {
	a.onEvent(nameSpace, eventType, listener, false)
}

// Once is the same as [On] except the listener is removed
// after the first dispatch, i.e. called only once.
func (a *App) EventOnce(nameSpace, eventType string, listener any) {
	a.onEvent(nameSpace, eventType, listener, true)
}

func (a *App) onEvent(
	nameSpace, eventType string,
	listener any,
	once bool,
) {
	if e := validateFunction(listener); e != nil {
		panic(e)
	}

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

func (a *App) processEvent(ev eventEntry) {
	// TODO: Call JS event listeners.
	//       Register listeners themselves should call Eval().

	for key, value := range a.eventListeners {
		if a.state == StateStopped {
			return
		}

		if key.eventType == ev.eventType {
			a.callEventListener(key, value, ev.args)
		}
	}
}

func (a *App) callEventListener(
	key listenerKey,
	value listenerValue,
	args []any,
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

	_, e := call[any](value.listener, args)
	if e != nil {
		a.Error(e)
	}
}
