package sourcery

import (
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/app"
)

type AppMessageProcessor = app.MessageProcessor
type AppState = app.State

type EventData = app.EventData
type EventListener = app.EventListener
type MessageData = app.MessageData

const (
	StateInit    = app.StateInit
	StateRunning = app.StateRunning
	StateStopped = app.StateStopped
)

var globalApp = app.New()

// Application returns the global app.
//
// Since all of the global app's functions are package
// public, there are very few reasons why you would need
// an explicit handle. Consider importing, creating, and
// managing an App directly with the app package.
func Application() *app.App {
	return globalApp
}

// ApplicationReset discards the underlying global app and
// creates a new one. Panic ensues if the current app is
// running.
func ApplicationReset() {
	if globalApp.RuntimeState() == StateRunning {
		panic("Can't do that while the current app is running")
	}

	globalApp = app.New()
}

// --- Window ---

func AppWindowDebug() {
	globalApp.WindowDebug()
}

func AppWindowSize(width, height int) {
	globalApp.WindowSize(width, height)
}

func AppWindowTitle(title string) {
	globalApp.WindowTitle(title)
}

// --- Errors ---

func AppError(e error) bool {
	return globalApp.Error(e)
}

func AppErrorAwait(e error) {
	globalApp.ErrorAwait(e)
}

func AppErrorProcessor(processor func(error)) {
	globalApp.ErrorProcessor(processor)
}

// --- Messages ---

// @deprecated
func MakeMessage(address string, args ...any) MessageData {
	return app.MakeMessage(address, args...)
}

func AppMessage(address string, args ...any) (any, error) {
	return globalApp.Message(address, args...)
}

func AppMessageOn(address string, handler AppMessageProcessor) {
	globalApp.MessageOn(address, handler)
}

func AppMessageOff(address string) {
	globalApp.MessageOff(address)
}

// --- Events ---

// @deprecated
func MakeEvent(eventType string, args ...any) EventData {
	return app.MakeEvent(eventType, args...)
}

func AppEvent(eventType string, args ...any) {
	globalApp.Event(eventType, args...)
}

func AppEventAwait(eventType string, args ...any) {
	globalApp.EventAwait(eventType, args...)
}

func AppEventOff(nameSpace, eventType string) {
	globalApp.EventOff(nameSpace, eventType)
}

func AppEventOn(nameSpace, eventType string, listener EventListener) {
	globalApp.EventOn(nameSpace, eventType, listener)
}

func AppEventOnce(nameSpace, eventType string, listener EventListener) {
	globalApp.EventOnce(nameSpace, eventType, listener)
}

// --- Server ---

func AppServerHandler(path string, handler http.Handler) {
	globalApp.ServerHandler(path, handler)
}

func AppServerFunc(path string, handler http.HandlerFunc) {
	globalApp.ServerFunc(path, handler)
}

func AppServerHost() string {
	return globalApp.ServerHost()
}

// --- Runtime ---

func AppRuntimeState() AppState {
	return globalApp.RuntimeState()
}

func AppRuntimeStart() {
	globalApp.RuntimeStart()
}

func AppRuntimeStop() {
	globalApp.RuntimeStop()
}

func AppRuntimeAwait() {
	globalApp.RuntimeAwait()
}
