package sourcery

import (
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/events"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/messages"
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
	}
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
