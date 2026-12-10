package sourcery

import (
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/app"
)

type Event = app.Event
type EventListener = app.EventListener
type Message = app.Message
type MessageHandler = app.MessageHandler
type State = app.State

const (
	StateInit       = app.StateInit
	StateRunning    = app.StateRunning
	StateTerminated = app.StateTerminated
)

var globalApp = app.New()

// App returns the global app.
//
// Since all of the global app's functions are package
// public, there are very few reasons why you would need
// an explicit handle. Consider importing, creating, and
// managing an App directly with the app package.
func App() app.App {
	return globalApp
}

// Reset discards the underlying app and creates a new one.
// Panic ensues if the current app is running.
func Reset() {
	if globalApp.Status() == StateRunning {
		panic("Can't do that while the current app is running")
	}

	globalApp = app.New()
}

func OptionErrorProcessor(processor func(error)) {
	globalApp.OptionErrorProcessor(processor)
}

func OptionDebug() {
	globalApp.OptionDebug()
}

func OptionTitle(title string) {
	globalApp.OptionTitle(title)
}

func OptionSize(width, height int) {
	globalApp.OptionSize(width, height)
}

// --- Message Bus ---

func MakeMessage(address string, args ...any) Message {
	return app.MakeMessage(address, args...)
}

func Respond(address string, handler MessageHandler) {
	globalApp.Respond(address, handler)
}

func Resign(address string) {
	globalApp.Resign(address)
}

func Request(address string, args ...any) (any, error) {
	return globalApp.Request(address, args...)
}

// --- Event Bus ---

func MakeEvent(eventType string, args ...any) Event {
	return app.MakeEvent(eventType, args...)
}

func On(nameSpace, eventType string, listener EventListener) {
	globalApp.On(nameSpace, eventType, listener)
}

func Once(nameSpace, eventType string, listener EventListener) {
	globalApp.Once(nameSpace, eventType, listener)
}

func Off(nameSpace, eventType string) {
	globalApp.Off(nameSpace, eventType)
}

func Offer(eventType string, args ...any) {
	globalApp.Offer(eventType, args...)
}

// --- Server ---

func Handle(path string, handler http.Handler) {
	globalApp.Handle(path, handler)
}

func HandleFunc(path string, handler http.HandlerFunc) {
	globalApp.HandleFunc(path, handler)
}

func Host() string {
	return globalApp.Host()
}

// --- Runtime ---

// Status returns the state of  app.
func Status() State {
	return globalApp.Status()
}

// Error adds an error to the error queue if it's not
// nil. The app will also put internal errors on the
// queue. Use [SetErrorProcessor] to set the handler
// for the queue. By default, errors are logged.
func Error(e error) {
	globalApp.Error(e)
}

// Launch starts the global application and blocks until it
// exits. Panic ensues if the global application is already
// running.
func Launch() {
	globalApp.Launch()
}

// Liberate terminates the global application causing
// [Launch] to return. Does nothing if the global
// application is not running.
func Liberate() {
	globalApp.Liberate()
}

func LayLow() {
	globalApp.LayLow()
}
