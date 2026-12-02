package sourcery

import (
	"net/http"
)

type App struct {
	// Config
	debug  bool
	title  string
	width  int
	height int

	// Runtime
	started bool
	done    chan bool

	messageBus *messageBus
	eventBus   *eventBus

	serverConfig *serverConfig
	server       *server
	serverErr    error
	serverDone   chan bool
}

func NewApp() App {
	return App{
		// Options
		debug:  false,
		title:  "Technotelicomnicon",
		width:  800,
		height: 600,

		// Runtime
		started: false,
		done:    make(chan bool),

		messageBus: newMessageBus(),
		eventBus:   newEventBus(32),

		serverConfig: newServerConfig(),
		server:       nil,
		serverDone:   make(chan bool),
	}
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

func (a *App) Preply(address string, handler MessageHandler) {
	a.messageBus.Preply(address, handler)
}

func (a *App) Purify(address string) {
	a.messageBus.Purify(address)
}

func (a *App) Pend(address string, args ...any) (any, error) {
	return a.messageBus.Pend(address, args...)
}

func (a *App) Post(address string, args ...any) {
	a.messageBus.Post(address, args...)
}

// --- Event System ---

func (a *App) On(nameSpace, eventType string, listener EventListener) {
	a.eventBus.On(nameSpace, eventType, listener)
}

func (a *App) Once(nameSpace, eventType string, listener EventListener) {
	a.eventBus.Once(nameSpace, eventType, listener)
}

func (a *App) Off(nameSpace, eventType string) {
	a.eventBus.Off(nameSpace, eventType)
}

func (a *App) Emit(eventType string, args ...any) {
	a.eventBus.Emit(eventType, args...)
}

// --- Server ---

func (a *App) Serve(path string, handler http.Handler) {
	a.serverConfig.Serve(path, handler)
}

func (a *App) ServeFunc(path string, handler http.HandlerFunc) {
	a.serverConfig.ServeFunc(path, handler)
}

func (a *App) Servers() map[string]http.Handler {
	return a.serverConfig.Servers()
}

func (a *App) ServerAddress() string {
	return a.server.Address()
}

func (a *App) ServerError() error {
	return a.serverErr
}

// --- Application ---

// Launch starts the application and blocks until it exits.
// Panic ensues if the application is already running.
func (a *App) Launch() {
	a.started = true

	go a.startServer()

	// ---------------------------
	// TODO: Run webview and block
	// ---------------------------

	a.stopServer()

	<-a.serverDone

	close(a.done)
}

func (a *App) startServer() {
	a.server, a.serverErr = a.serverConfig.NewServer()
	if a.serverErr != nil {
		return
	}

	// Blocks until server is terminated or fails to start.
	a.serverErr = a.server.Run()

	close(a.serverDone)
}

func (a *App) stopServer() {
	a.serverErr = a.server.Terminate()
	a.server = nil
}

// Liberate terminates the application causing [Launch] to
// return. Does nothing if the application is not running.
func (a *App) Liberate() {
	// TODO
}

// LayLow waits until the application is terminated and
// has finished cleaning up before exiting.
func (a *App) LayLow() {
	<-a.done
}
