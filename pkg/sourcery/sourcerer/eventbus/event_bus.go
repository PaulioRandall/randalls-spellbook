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
	Bind(jsName string, goFunc any) error
	Init(js string)
	Eval(js string)
}

type eventEntry struct {
	eventType string
	args      []any
}

// EventBus sends events to JS webview listeners.
type EventBus struct {
	webview    WebView
	eventQueue *queue.ProcessQueue[eventEntry]
	eventDone  chan bool
}

// New returns a new event bus.
func New(webview WebView) (*EventBus, error) {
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
