package sourcery

import (
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2/app"
)

type EventData = app.EventData
type EventListener = app.EventListener
type MessageData = app.MessageData
type MessageProcessor = app.MessageProcessor
type State = app.State

const (
	StateInit       = app.StateInit
	StateRunning    = app.StateRunning
	StateTerminated = app.StateTerminated
)

var globalApp = app.New()

// GlobalApp returns the global app.
//
// Since all of the global app's functions are package
// public, there are very few reasons why you would need
// an explicit handle. Consider importing, creating, and
// managing an App directly with the app package.
func GlobalApp() app.App {
	return globalApp
}

// GlobalReset discards the underlying app and creates a
// new one. Panic ensues if the current app is running.
func GlobalReset() {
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

// --- MessageData Bus ---

func MakeMessage(address string, args ...any) MessageData {
	return app.MakeMessage(address, args...)
}

func MessageHandle(address string, handler MessageProcessor) {
	globalApp.MessageHandle(address, handler)
}

func MessageUnhandle(address string) {
	globalApp.MessageUnhandle(address)
}

func Message(address string, args ...any) (any, error) {
	return globalApp.Message(address, args...)
}

// --- Event Bus ---

func MakeEvent(eventType string, args ...any) EventData {
	return app.MakeEvent(eventType, args...)
}

func EventOn(nameSpace, eventType string, listener EventListener) {
	globalApp.EventOn(nameSpace, eventType, listener)
}

func EventOnce(nameSpace, eventType string, listener EventListener) {
	globalApp.EventOnce(nameSpace, eventType, listener)
}

func EventOff(nameSpace, eventType string) {
	globalApp.EventOff(nameSpace, eventType)
}

func Event(eventType string, args ...any) {
	globalApp.Event(eventType, args...)
}

// --- Server ---

func ServerHandler(path string, handler http.Handler) {
	globalApp.ServerHandler(path, handler)
}

func ServerFunc(path string, handler http.HandlerFunc) {
	globalApp.ServerFunc(path, handler)
}

func ServerHost() string {
	return globalApp.ServerHost()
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

func Laylow() {
	globalApp.Laylow()
}

// Liberate terminates the global application causing
// [Launch] to return. Does nothing if the global
// application is not running.
func Liberate() {
	globalApp.Liberate()
}
