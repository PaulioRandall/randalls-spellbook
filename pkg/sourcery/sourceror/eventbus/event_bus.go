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
	webview              WebView
	eventQueue           *queue.ProcessQueue[eventEntry]
	eventProcessedSignal chan bool
}

// New returns a new event bus.
func New(webview WebView) (*EventBus, error) {
	eb := &EventBus{webview: webview}
	eb.eventQueue = queue.NewProcessQueue(eb.processEvent)

	webview.Bind("_eventbus_eventProcessed", eb.eventProcessed)

	webview.Init(`_eventbus_listeners = new Map();`)

	webview.Init(`
		AppEvent = function(eventType, ...args) {
			for (const [entry, rod] of _events_listeners) {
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
	eb.eventProcessedSignal = make(chan bool)

	jsonArgs, e := jsonifyArgs(ev.args)
	if e != nil {
		log.Println(e)
		return
	}

	js := fmt.Sprintf(`
			try {
				_eventbus_processEvent(%s, ...JSON.Parse(%s));
			} finally {
				_eventbus_eventProcessed();
			}
		`,
		ev.eventType,
		jsonArgs,
	)

	eb.webview.Eval(js)
	<-eb.eventProcessedSignal
}

func (eb *EventBus) eventProcessed() {
	close(eb.eventProcessedSignal)
}

func jsonifyArgs(args []any) (string, error) {
	jsonByteArgs, e := json.Marshal(
		args,
		jsontext.EscapeForJS(true),
	)
	if e != nil {
		return "", fmt.Errorf("Unable to jsonify args: %w", e)
	}
	return string(jsonByteArgs), nil
}
