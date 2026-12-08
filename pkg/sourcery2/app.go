package sourcery

import (
	"log"
	"net"
	"net/http"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/queue"
)

type AppState int

const (
	AppStateInit AppState = iota
	AppStateRunning
	AppStateTerminated
)

type App struct {
	// Config
	debug  bool
	title  string
	width  int
	height int

	// Runtime
	state AppState
	done  chan bool

	errorQueue *queue.ProcessQueue[error]

	messageHandlers map[string]MessageHandler

	eventListeners map[listenerKey]listenerValue
	eventQueue     *queue.ProcessQueue[Event]
	eventBusActive chan bool
	eventBusDone   chan bool

	serverEndpoints map[string]http.Handler
	serverListener  net.Listener
	serverAddress   string
	server          *http.Server
	serverDone      chan bool

	webview engine.WebView
}

func NewApp() App {
	a := App{
		// Options
		debug:  false,
		title:  "Technotelicomnicon",
		width:  800,
		height: 600,

		// Runtime
		state: AppStateInit,
		done:  make(chan bool),

		messageHandlers: map[string]MessageHandler{},

		eventListeners: map[listenerKey]listenerValue{},
		eventBusActive: make(chan bool),
		eventBusDone:   make(chan bool),

		serverEndpoints: map[string]http.Handler{},
		serverDone:      make(chan bool),
	}

	a.errorQueue = queue.NewProcessQueue(defaultErrorProcessor)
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

// SetErrorProcessor sets the function that processes items
// sent to the error queue through [App.Error].
func (a *App) SetErrorProcessor(processor func(error)) {
	a.errorQueue.SetProcessor(processor)
}

// Watch enables debug mode. Panic ensues if the app is not
// in the initialisation state.
func (a *App) Watch() {
	if a.state > AppStateInit {
		panic("Can't do that after the app has launched")
	}

	a.debug = true
}

// WindowTitle sets application title. Panic ensues if the
// app is not in the initialisation state.
func (a *App) WindowTitle(title string) {
	if a.state > AppStateInit {
		panic("Can't do that after the app has launched")
	}

	a.title = title
}

// WindowSize sets the initial size of the application
// window. Panic ensues if the app is not in the
// initialisation state.
func (a *App) WindowSize(width, height int) {
	if a.state > AppStateInit {
		panic("Can't do that after the app has launched")
	}

	a.width = width
	a.height = height
}

func (a *App) State() AppState {
	return a.state
}

// Launch starts the application and blocks until it exits.
// Panic ensues if the application is already running.
func (a *App) Launch() {
	a.state = AppStateRunning

	// TODO: Add graceful shutdown mode that waits for
	// termination goroutines.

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

	defer a.finaliseAppExit()

	// *** APP START ***
	go a.runServer()
	a.runWebview()
	// *** APP STOP ***

	a.shutdownServer()

	a.cleanUpWebview()
	a.cleanUpServer()
}

func (a *App) setupWebview() {
	a.webview = engine.New(a.debug)
	a.webview.SetTitle(a.title)
	a.webview.SetSize(a.width, a.height, engine.HintNone)
	a.webview.Navigate(a.serverAddress)
	a.webview.Init(`const Go = {}`)
}

func (a *App) setupMessageBus() {
	e := a.webview.Bind("_GoRequest", a.Request)
	if !a.Error(e) {
		a.webview.Init(`Go.Request = _GoRequest;`)
	}
}

func (a *App) setupEventBus() {
	e := a.webview.Bind("_GoEmit", a.Emit)
	if !a.Error(e) {
		a.webview.Init(`Go.Emit = _GoEmit;`)
	}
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

func (a *App) finaliseAppExit() {
	a.state = AppStateTerminated
	close(a.done)
}

// Liberate terminates the application causing [Launch] to
// return after clean up. Does nothing if the application
// is not running.
func (a *App) Liberate() {
	if a.webview == nil {
		a.webview.Terminate()
	}
}

// LayLow waits until the application has terminated and
// finished cleaning up.
func (a *App) LayLow() {
	<-a.done
}

func defaultErrorProcessor(e error) {
	log.Println(e)
}
