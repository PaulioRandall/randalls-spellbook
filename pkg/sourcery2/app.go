package sourcery

import (
	"net"
	"net/http"
	"slices"
	"sync"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"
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

	errorMutex sync.Mutex
	errorList  []error

	messageBus *messageBus

	eventListeners map[listenerKey]listenerValue
	eventQueue     chan Event
	eventRunning   chan bool
	eventDone      chan bool

	serverEndpoints map[string]http.Handler
	serverListener  net.Listener
	serverAddress   string
	server          *http.Server
	serverDone      chan bool

	webview    engine.WebView
	webviewErr error
}

func NewApp() App {
	return App{
		// Options
		debug:  false,
		title:  "Technotelicomnicon",
		width:  800,
		height: 600,

		// Runtime
		state: AppStateInit,
		done:  make(chan bool),

		errorMutex: sync.Mutex{},

		messageBus: newMessageBus(),

		eventListeners: map[listenerKey]listenerValue{},
		eventQueue:     make(chan Event, 16),
		eventRunning:   make(chan bool),
		eventDone:      make(chan bool),

		serverEndpoints: map[string]http.Handler{},
		serverDone:      make(chan bool),
	}
}

func (a *App) reportError(v any) {
	// TODO: add to linked list queue
	// TODO: have some way for user to process errors
}

func (a *App) addError(e error) {
	if e != nil {
		a.errorMutex.Lock()
		defer a.errorMutex.Unlock()
		a.errorList = append(a.errorList, e)
	}
}

func (a *App) Errors() []error {
	a.errorMutex.Lock()
	defer a.errorMutex.Unlock()
	return slices.Clone(a.errorList)
}

// --- Config ---

// Watch enables debug mode.
func (a *App) Watch() {
	a.debug = true
}

// WindowTitle sets application title.
func (a *App) WindowTitle(title string) {
	a.title = title
}

// WindowSize sets the initial size of the application
// window.
func (a *App) WindowSize(width, height int) {
	a.width = width
	a.height = height
}

// --- Message Bus ---

func (a *App) Respond(address string, handler MessageHandler) {
	a.messageBus.Respond(address, handler)
}

func (a *App) Resign(address string) {
	a.messageBus.Resign(address)
}

func (a *App) Request(address string, args ...any) (any, error) {
	return a.messageBus.Request(address, args...)
}

// --- Application ---

func (a *App) WebViewError() error {
	return a.webviewErr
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

	a.setupServer()

	if len(a.errorList) == 0 {
		go a.runServer()
		go a.runEventBus()

		a.startWebview()
	}

	go a.shutdownServer()
	go a.shutdownEventBus()

	a.cleanUpWebview()

	a.state = AppStateTerminated

	close(a.done)
}

func (a *App) startWebview() {
	a.webview = engine.New(a.debug)

	a.webview.SetTitle(a.title)
	a.webview.SetSize(a.width, a.height, engine.HintNone)
	a.webview.Navigate(a.serverAddress)

	a.bindServices()

	if a.webviewErr == nil {
		a.webview.Run()
	}
}

func (a *App) cleanUpWebview() {
	a.webview.Destroy()
	a.webview = nil
}

func (a *App) bindServices() {
	a.webviewErr = a.webview.Bind("_GoRequest", a.messageBus.Request)
	if a.webviewErr != nil {
		return
	}

	a.webviewErr = a.webview.Bind("_GoEmit", a.Emit)
	if a.webviewErr != nil {
		return
	}

	a.webview.Init(`
		var Go = {
			Request: _GoRequest,
			Emit: _GoEmit,
		}
	`)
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
