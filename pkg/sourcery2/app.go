package sourcery

import (
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/events"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/messages"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/server"
)

type application struct {
	// Config
	debug  bool
	title  string
	width  int
	height int

	// Runtime
	running bool
	done    chan bool

	messageBus  *messages.MessageBus
	eventSystem *events.EventBus

	serverConfig *server.ServerConfig
	server       *server.Server
	serverErr    error
	serverDone   chan bool
}

func makeApplication() application {
	return application{
		// Options
		debug:  false,
		title:  "Technotelicomnicon",
		width:  800,
		height: 600,

		// Runtime
		running: false,
		done:    make(chan bool),

		messageBus:  messages.NewMessageBus(),
		eventSystem: events.NewEventBus(),

		serverConfig: server.NewServerConfig(),
		server:       nil,
		serverDone:   make(chan bool),
	}
}

// --- Config ---

// Debug enables debug mode.
func (a *application) Debug() {
	a.debug = true
}

// Title sets application title.
func (a *application) Title(title string) {
	a.title = title
}

// Size sets the initial size of the application
// window.
func (a *application) Size(width, height int) {
	a.width = width
	a.height = height
}

// --- Message Bus ---

type Message = messages.Message
type MessageHandler = messages.MessageHandler

func (a *application) Respond(address string, handler MessageHandler) {
	a.messageBus.Respond(address, handler)
}

func (a *application) Resign(address string) {
	a.messageBus.Resign(address)
}

func (a *application) Request(address string, args ...any) (any, error) {
	return a.messageBus.Request(address, args...)
}

func (a *application) Post(address string, args ...any) {
	a.messageBus.Post(address, args...)
}

// --- Event System ---

type Event = events.Event
type EventListener = events.EventListener

func (a *application) PostBuffer(size int) {
	a.eventSystem.SetQueueSize(size)
}

func (a *application) On(nameSpace, eventType string, listener EventListener) {
	a.eventSystem.On(nameSpace, eventType, listener)
}

func (a *application) Once(nameSpace, eventType string, listener EventListener) {
	a.eventSystem.Once(nameSpace, eventType, listener)
}

func (a *application) Off(nameSpace, eventType string) {
	a.eventSystem.Off(nameSpace, eventType)
}

func (a *application) Emit(eventType string, args ...any) {
	a.eventSystem.Emit(eventType, args...)
}

// --- Server ---

func (a *application) Handle(path string, handler http.Handler) {
	a.serverConfig.Handle(path, handler)
}

func (a *application) HandleFunc(path string, handler http.HandlerFunc) {
	a.serverConfig.HandleFunc(path, handler)
}

func (a *application) Handlers() map[string]http.Handler {
	return a.serverConfig.Handlers()
}

func (a *application) ServerAddress() string {
	return a.server.Address()
}

func (a *application) ServerError() error {
	return a.serverErr
}

// --- Application ---

// Run starts the application and blocks until it exits.
// Panic ensues if the application is already running.
func (a *application) Run() {
	go a.startServer()

	// ---------------------------
	// TODO: Run webview and block
	// ---------------------------

	a.stopServer()

	<-a.serverDone

	close(a.done)
}

func (a *application) startServer() {
	a.server, a.serverErr = a.serverConfig.NewServer()
	if a.serverErr != nil {
		return
	}

	// Blocks until server is terminated or fails to start.
	a.serverErr = a.server.Run()

	close(a.serverDone)
}

func (a *application) stopServer() {
	a.serverErr = a.server.Terminate()
	a.server = nil
}

// Terminate terminates the application causing [Start] to
// return. Does nothing if the application is not running.
func (a *application) Terminate() {
	// TODO
}

// WaitForTermination waits until the application is
// terminated and has finished cleaning up.
func (a *application) WaitForTermination() {
	<-a.done
}
