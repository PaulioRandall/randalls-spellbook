package eventbus

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log"

	"github.com/PaulioRandall/util-go/queue"
)

// WebView functions needed.
type WebView interface {
	// Dispatch to dispatch Eval calls.
	Dispatch(f func())

	// Bind binds a function used to signal when all event
	// listeners have been called on the JS side.
	Bind(jsName string, goFunc any) error

	// Init is used to setup listener subscription and
	// calling on the JS side.
	Init(js string)

	// Eval is used to call JS side listeners for each event.
	Eval(js string)
}

type eventEntry struct {
	eventType string
	args      []any
}

// EventBus sends events to JS webview listeners. Use
// [New] to create a new instance.
type EventBus struct {
	webview    WebView
	eventQueue *queue.ProcessQueue[eventEntry]
	eventDone  chan struct{}
}

// New returns a new event bus. As part of creating the
// EventBus, the JS side is setup using [WebView.Bind] and
// [WebView.Init]. [WebView.Eval] is used to fire events.
// Only call this function from the main WebView thread.
func New() *EventBus {
	eb := &EventBus{}
	eb.eventQueue = queue.NewProcessQueue(eb.processEvent)
	return eb
}

// Setup ties the EventBus to the webview. The JS is
// initialised with the following user functions:
//   - AppEventOn - Register event listener.
//   - AppEventOnce - Register event listener that only runs once.
//   - AppEventOff - Unregister an event listener.
//   - AppEvent - Fire an event.
func (eb *EventBus) Setup(webview WebView) error {
	if eb.webview != nil {
		panic("This EventBus is already bound to a Webview")
	}

	if webview == nil {
		panic("The passed Webview is nil")
	}

	eb.webview = webview

	e := webview.Bind(
		"_eventbus_eventProcessed",
		eb.eventProcessed,
	)
	if e != nil {
		return e
	}

	webview.Init(`_eventbus_listeners = new Map();`)

	webview.Init(`
		function AppEvent(eventType, ...args) {
			for (const [entry, rod] of _eventbus_listeners) {
				if (entry.eventType !== eventType) {
					continue;
				}

				try {
					entry.listener(...args);
				} catch (e) {
					console.error(e);
				}

				if (rod) {
					_eventbus_listeners.delete(entry);
				}
			}
		};
	`)

	webview.Init(`
		function AppEventOn(eventType, listener) {
			_eventbus_listeners.set({ eventType, listener }, false);
		};
	`)

	webview.Init(`
		function AppEventOnce(eventType, listener) {
			_eventbus_listeners.set({ eventType, listener }, true);
		};
	`)

	webview.Init(`
		function AppEventOff(eventType, listener) {
			_eventbus_listeners.delete({ eventType, listener });
		};
	`)

	webview.Init(`
		function _eventbus_goAppEvent(eventType, args) {
			try {
				AppEvent(eventType, ...args);
			} catch (e) {
				console.error(e);
			} finally {
				_eventbus_eventProcessed().catch(console.error);
			}
		};
	`)

	return nil
}

// Event dispatches an event to all JS listeners.
//
// Calling Event adds a request to the event queue then
// returns. The event bus will process the queue
// sequentially in its own time on a single goroutine.
func (eb *EventBus) Event(eventType string, args ...any) {
	eb.eventQueue.Push(eventEntry{
		eventType,
		args,
	})
}

// EventAwait dispatches an event the same as [Event]. If
// eventType is not empty, but execution is suspended
// until the event has been handled. If eventType is empty
// then no event is queued and execution is suspended until
// the whole event queue is empty. The latter case is
// useful on app exit when you want to ensure all exit
// related events have finished.
func (eb *EventBus) EventAwait(eventType string, args ...any) {
	if eventType == "" {
		eb.eventQueue.Wait()
		return
	}

	eb.eventQueue.Await(eventEntry{
		eventType,
		args,
	})
}

func (eb *EventBus) processEvent(ev eventEntry) {
	defer func() {
		if r := recover(); r != nil {
			log.Println(r)
		}
	}()

	jsonByteArgs, e := json.Marshal(
		ev.args,
		jsontext.EscapeForJS(true),
	)

	if e != nil {
		e = fmt.Errorf("Unable to jsonify args: %w", e)
		log.Println(e)
		return
	}

	js := fmt.Sprintf(
		`_eventbus_goAppEvent(%q, JSON.parse(%q));`,
		ev.eventType,
		string(jsonByteArgs),
	)

	eb.eventDone = make(chan struct{})
	eb.webview.Dispatch(func() {
		eb.webview.Eval(js)
	})
	<-eb.eventDone
}

func (eb *EventBus) eventProcessed() {
	close(eb.eventDone)
}
