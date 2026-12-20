package eventbus

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"log"

	"github.com/PaulioRandall/randalls-spellbook/pkg/queue"
)

// TODO: Needs testing

// WebView functions needed.
type WebView interface {
	// Bind binds a function used to signal when all event
	// listeners have been called on the JS side.
	Bind(jsName string, goFunc any) error

	// Init is used within [New] to setup JS user functions
	// and associated code that manages listener registration
	// and event dispatch.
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
	eventDone  chan bool
}

// New returns a new event bus. As part of creating the
// EventBus, the JS side is setup using [WebView.Bind] and
// [WebView.Init]. [WebView.Eval] is used to fire events.
func New(webview WebView) (*EventBus, error) {
	if webview == nil {
		panic("WebView must not be nil")
	}

	eb := &EventBus{webview: webview}
	eb.eventQueue = queue.NewProcessQueue(eb.processEvent)

	webview.Bind("_eventbus_eventProcessed", eb.eventProcessed)

	webview.Init(`
		_eventbus_goAppEvent = function(eventType, args) {
			try {
				AppEvent(eventType, ...args);
			} catch (e) {
				console.error(e);
			} finally {
				_eventbus_eventProcessed().catch(console.error);
			}
		};
	`)

	webview.Init(`_eventbus_listeners = new Map();`)

	webview.Init(`
		AppEvent = function(eventType, ...args) {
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
		AppEventOn = function(eventType, listener) {
			_eventbus_listeners.set({ eventType, listener }, false);
		};
	`)

	webview.Init(`
		AppEventOnce = function(eventType, listener) {
			_eventbus_listeners.set({ eventType, listener }, true);
		};
	`)

	webview.Init(`
		AppEventOff = function(eventType, listener) {
			_eventbus_listeners.delete({ eventType, listener });
		};
	`)

	return eb, nil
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

// Shutdown permanently stops the event bus.
func (eb *EventBus) Shutdown() {
	eb.eventQueue.Halt()
}

// WaitForShutdown suspends execution until the event bus
// has shutdown.
func (eb *EventBus) WaitForShutdown() {
	eb.eventQueue.WaitOnProcessing()
}

func (eb *EventBus) processEvent(ev eventEntry) {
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
		`_eventbus_goAppEvent(%s, JSON.Parse(%s))`,
		ev.eventType,
		string(jsonByteArgs),
	)

	eb.webview.Eval(js)
	<-eb.eventDone
}

func (eb *EventBus) eventProcessed(err any) {
	eb.eventDone <- true
}
