package app

import (
	"log"
	"net"
	"net/http"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/queue"
)

// State represents the state of an [App].
type State int

const (
	// StateInit is the initital, unstarted, state of
	// an [App].
	StateInit State = iota

	// StateRunning indicates an [App] is either starting or
	// has started.
	StateRunning

	// StateStopped indicates an [App] is shutting down or
	// has shutdown.
	StateStopped
)

// App is a wizard squared.
type App struct {
	// Config
	debug  bool
	title  string
	width  int
	height int

	// Runtime
	state State
	done  chan bool

	errorQueue *queue.ProcessQueue[error]

	messageHandlers map[string]any

	eventListeners map[listenerKey]listenerValue
	eventQueue     *queue.ProcessQueue[eventEntry]

	serverHandlers map[string]http.Handler
	serverListener net.Listener
	serverHost     string
	server         *http.Server
	serverDone     chan bool

	webview engine.WebView
}

// New returns a new app.
func New() *App {
	a := &App{
		debug:  false,
		title:  "Technotelicomnicon",
		width:  800,
		height: 600,

		messageHandlers: map[string]any{},

		eventListeners: map[listenerKey]listenerValue{},

		serverHandlers: map[string]http.Handler{},
		serverDone:     make(chan bool),

		done: make(chan bool),
	}

	a.errorQueue = queue.NewProcessQueue(func(e error) {
		log.Println(e)
	})
	a.eventQueue = queue.NewProcessQueue(a.processEvent)
	return a
}

// Error adds an error to the error queue if it's not
// nil. The app will also put internal errors on the
// queue. Use [App.SetErrorProcessor] to set the handler
// for the queue. By default, errors are logged.
func (a *App) Error(e error) bool {
	if e != nil {
		a.errorQueue.Push(e)
		return true
	}
	return false
}

// ErrorAwait suspends execution until the error queue is
// empty. Useful after app exit to ensure errors are
// logged or handled before the program exits.
func (a *App) ErrorAwait(e error) {
	if e != nil {
		a.errorQueue.Await(e)
	} else {
		a.errorQueue.Wait()
	}
}

// ErrorProcessor sets the function that processes
// items sent to the error queue through [App.Error].
func (a *App) ErrorProcessor(processor func(error)) {
	a.errorQueue.SetProcessor(processor)
}

// -- Window ---

// WindowDebug enables debug mode. Panic ensues if the app
// is not in the initialisation state.
func (a *App) WindowDebug() {
	if a.state > StateInit {
		panic("Can't do that after the app has launched")
	}

	a.debug = true
}

// WindowSize sets the initial size of the application
// window. Panic ensues if the app is not in the
// initialisation state.
func (a *App) WindowSize(width, height int) {
	if a.webview != nil {
		a.webview.SetSize(width, height, engine.HintNone)
	} else {
		a.width = width
		a.height = height
	}
}

// WindowTitle sets application title. Panic ensues if the
// app is not in the initialisation state.
func (a *App) WindowTitle(title string) {
	if a.webview != nil {
		a.webview.Dispatch(func() {
			a.webview.SetTitle(title)
		})
	} else {
		a.title = title
	}
}

// -- Runtime --

// RuntimeStart starts the application and blocks until
// it exits. Panic ensues if the application is already
// running.
func (a *App) RuntimeStart() {
	a.state = StateRunning

	// Server 1st because webview setup depends on it.
	e := a.setupServer()
	if a.Error(e) {
		return
	}

	// Webview 2nd because the even and message busses depend
	// on it.
	a.setupWebview()

	// Everything else last.
	a.setupMessageBus()
	a.setupEventBus()

	defer close(a.done)

	// *** APP START ***
	go a.runServer()
	a.runWebview()
	// *** APP STOP ***

	a.state = StateStopped
	a.cleanUpWebview()
	a.shutdownServer()
	a.cleanUpServer()
}

func (a *App) setupWebview() {
	a.webview = engine.New(a.debug)
	a.webview.SetTitle(a.title)
	a.webview.SetSize(a.width, a.height, engine.HintNone)
	a.webview.Navigate("http://" + a.serverHost)
	a.webview.Init(`const Go = {}`)
}

func (a *App) setupMessageBus() {
	e := a.webview.Bind("_GoMessage", func(address string, args ...any) (any, error) {
		return a.Message[any](address, args...)
	})
	if !a.Error(e) {
		a.webview.Init(`Go.Message = _GoMessage;`)
	}
}

func (a *App) setupEventBus() {
	e := a.webview.Bind("_GoEvent", a.Event)
	if !a.Error(e) {
		a.webview.Init(`Go.Event = _GoEvent;`)
	}

	a.webview.Init(`
		Go._eventListeners = new Map();
		Go._EventCall = function(json) {
			const event = JSON.parse(json)

			for (const [entry, rod] of Go._eventListeners) {
				if (entry.eventType !== event.eventType) {
					continue;
				}

				try {
					entry.listener(event.args...);
				} catch (e) {
					console.log(e)
				}

				if (rod) {
					Go._eventListeners.delete(entry);
				}
			}
		};
		Go.EventOn = function(eventType, listener) {
			Go._eventListeners.set({ eventType, listener }, false)
		};
		Go.EventOnce = function(eventType, listener) {
			Go._eventListeners.set({ eventType, listener }, true)
		};
		Go.EventOff = function(eventType, listener) {
			Go._eventListeners.delete({ eventType, listener })
		};
	`)
}

func (a *App) runWebview() {
	defer func() {
		if r := recover(); r != nil {
			// TODO: Add a.Error()?
		}
	}()
	a.webview.Run()
}

func (a *App) cleanUpWebview() {
	a.webview.Destroy()
	a.webview = nil
}

// RuntimeAwait waits until the application has terminated
// and finished cleaning up.
func (a *App) RuntimeAwait() {
	<-a.done
}

// RuntimeStop terminates the application causing [Launch]
// to return after clean up. Does nothing if the
// application is not running.
func (a *App) RuntimeStop() {
	if a.webview == nil {
		a.webview.Terminate()
	}
}

// RuntimeState returns the current app state.
func (a *App) RuntimeState() State {
	return a.state
}
