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

	messageBus  *messages.MessageBus
	eventSystem *events.EventBus
	server      *server.Server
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

		messageBus:  messages.NewMessageBus(),
		eventSystem: events.NewEventBus(),
		server:      server.NewServer(),
	}
}

// --- Config ---

// Debug enables or disables debugging.
func (a *application) Debug(enable bool) {
	a.debug = enable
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

func (a *application) Receive(address string, handler MessageHandler) {
	a.messageBus.Receive(address, handler)
}

func (a *application) Resign(address string) {
	a.messageBus.Resign(address)
}

func (a *application) Query(address string, args ...any) (any, error) {
	return a.messageBus.Query(address, args...)
}

func (a *application) Send(address string, args ...any) {
	a.messageBus.Send(address, args...)
}

// --- Event System ---

type Event = events.Event
type EventListener = events.EventListener

func EventArg[T any](ev Event, idx int) (T, bool) {
	return events.EventArg[T](ev, idx)
}

func (a *application) SetEventQueueSize(size int) {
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

func (a *application) Post(eventType string, args ...any) {
	a.eventSystem.Post(eventType, args...)
}

// --- Server ---

func (a *application) Handler(path string, handler http.Handler) {
	a.server.Handler(path, handler)
}

func (a *application) Handle(path string, handler http.HandlerFunc) {
	a.server.Handle(path, handler)
}

func (a *application) HasEndpoints() bool {
	return a.server.HasEndpoints()
}

func (a *application) OnServerStart(callback func(addr string)) {
	a.server.OnStart(callback)
}

func (a *application) ServerAddress() string {
	return a.server.Address()
}

// --- Application ---

// Start starts the application and blocks until it exits.
// Panic ensues if the application is already running.
func (a *application) Start() error {
	// TODO: Copy code from other sourcery package.
	return nil
}

// Shutdown terminates the application causing [Start] to
// return. Does nothing if the application is not running.
func (a *application) Shutdown() {
	// TODO
}
