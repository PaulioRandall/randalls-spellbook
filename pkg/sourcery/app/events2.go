package app

import (
	"fmt"
)

type listenerKey2 struct {
	nameSpace string
	eventType string
}

type listenerValue2 struct {
	listener         any
	removeOnDispatch bool
}

type eventData struct {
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
func (a *App) Event2(eventType string, args ...any) {
	/*
		a.eventQueue.Push(eventData{
			eventType,
			args,
		})
	*/
}

// EventAwait dispatches an event (see [App.Event]) if
// eventType is not empty, but execution is suspended
// until the event has been handled. If eventType is empty
// then no event is queued and execution is suspended until
// the whole event queue is empty. The latter case is
// useful on app exit when you want to ensure all exit
// related events have finished.
func (a *App) EventAwait(eventType string, args ...any) {
	/*
		if eventType == "" {
			a.eventQueue.Wait()
			return
		}

		a.eventQueue.Await(eventData{
			eventType,
			args,
		})
	*/
}

// Off unregisters a event listener with the specified
// nameSpace and eventType combination.
func (a *App) EventOff2(nameSpace, eventType string) {
	// Remove all entries.
	if nameSpace == "" && eventType == "" {
		clear(a.eventListeners2)
		return
	}

	// Remove specific entry.
	if nameSpace != "" && eventType != "" {
		delete(a.eventListeners2, listenerKey2{
			nameSpace,
			eventType,
		})
		return
	}

	// Remove eventType.
	if nameSpace == "" {
		for key := range a.eventListeners2 {
			if key.eventType == eventType {
				delete(a.eventListeners2, key)
			}
		}
		return
	}

	// Remove nameSpace.
	for key := range a.eventListeners2 {
		if key.nameSpace == nameSpace {
			delete(a.eventListeners2, key)
		}
	}
}

// EventOn registers an event listener for the specified
// nameSpace and eventType. Panic ensues if either
// nameSpace or eventType is empty or the combination of
// nameSpace and eventType is already assigned.
func (a *App) EventOn2(nameSpace, eventType string, listener any) {
	a.onEvent2(nameSpace, eventType, listener, false)
}

// Once is the same as [On] except the listener is removed
// after the first dispatch, i.e. called only once.
func (a *App) EventOnce2(nameSpace, eventType string, listener any) {
	a.onEvent2(nameSpace, eventType, listener, true)
}

func (a *App) onEvent2(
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

	key := listenerKey2{
		nameSpace: nameSpace,
		eventType: eventType,
	}

	if _, ok := a.eventListeners2[key]; ok {
		err := fmt.Sprintf(
			"Event listener already exists for name space and event type combination: '%s' and '%s'",
			nameSpace,
			eventType,
		)
		panic(err)
	}

	a.eventListeners2[key] = listenerValue2{
		listener:         listener,
		removeOnDispatch: once,
	}
}

func (a *App) processEvent2(ev eventData) {
	// TODO: Call JS event listeners.
	//       Register listeners themselves should call Eval().

	for key, value := range a.eventListeners2 {
		if a.state == StateStopped {
			return
		}

		if key.eventType == ev.eventType {
			a.callEventListener2(key, value, ev)
		}
	}
}

func (a *App) callEventListener2(
	key listenerKey2,
	value listenerValue2,
	ev eventData,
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
			delete(a.eventListeners2, key)
		}
	}()

	//value.listener(ev)
}
