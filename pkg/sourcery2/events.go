package sourcery

import (
	"fmt"
	"sync"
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

// Type returns the event's type.
func (ev Event) Type() string {
	return ev.eventType
}

// Arg returns the argument at the given index and true.
// Else nil is retuned with false. Use [EventArg] as a
// convenience for returning a typed value.
func (ev Event) Arg[T any](idx int) (T, bool) {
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

// On registers an event listener for the specified
// nameSpace and eventType. Panic ensues if either
// nameSpace or eventType is empty or the combination of
// nameSpace and eventType is already assigned.
func (a *App) On(nameSpace, eventType string, listener EventListener) {
	a.onEvent(nameSpace, eventType, listener, false)
}

// Once is the same as [On] except the listener is removed
// after the first dispatch, i.e. called only once.
func (a *App) Once(nameSpace, eventType string, listener EventListener) {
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

// Off unregisters a event listener with the specified
// nameSpace and eventType combination.
func (a *App) Off(nameSpace, eventType string) {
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

// Emit dispatches an event to all handlers, in the order
// they were registered, for the eventType. Nothing happens
// if there are no handlers registered.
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
func (a *App) Emit(eventType string, args ...any) {
	a.eventQueue <- Event{
		eventType,
		args,
	}
}

func (a *App) runEventBus() {
	defer close(a.eventDone)

	for {
		select {
		case ev := <-a.eventQueue:
			a.processEvent(ev)
		case <-a.eventRunning:
			return
		}
	}
}

func (a *App) shutdownEventBus() {
	close(a.eventRunning)
	<-a.eventDone
}

func (a *App) processEvent(ev Event) {
	// TODO: Call JS event listeners
	// There's no sync webview call. We may have to:
	// 1. call Eval()
	// 2. call wg.Add(1) - wg will have to moved to the App
	// 3. then Eval() calls the JS event handlers
	// 4. then Eval() finally calls a bound function that
	// performs wg.Done() once all handlers have been called
	// (use JS try-catch-finally block)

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
	ev Event,
) {
	defer func() {
		r := recover()
		a.reportError(r)

		if value.removeOnDispatch {
			delete(a.eventListeners, key)
		}
	}()

	value.listener(ev)
}
