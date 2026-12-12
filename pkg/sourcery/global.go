package sourcery

import (
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/app"
)

type EventData = app.EventData
type EventListener = app.EventListener
type MessageData = app.MessageData
type MessageProcessor = app.MessageProcessor
type State = app.State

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

// --- Options ---

func AppOptionDebug() {
	globalApp.OptionDebug()
}

func AppOptionErrorProcessor(processor func(error)) {
	globalApp.OptionErrorProcessor(processor)
}

func AppOptionSize(width, height int) {
	globalApp.OptionSize(width, height)
}

func AppOptionTitle(title string) {
	globalApp.OptionTitle(title)
}

// --- Errors ---

func AppError(e error) bool {
	return globalApp.Error(e)
}

func AppErrorWait() {
	globalApp.ErrorWait()
}

// --- Messages ---

// @deprecated
func MakeMessage(address string, args ...any) MessageData {
	return app.MakeMessage(address, args...)
}

func AppMessage(address string, args ...any) (any, error) {
	return globalApp.Message(address, args...)
}

func AppMessageResponse(address string, handler MessageProcessor) {
	globalApp.MessageResponse(address, handler)
}

func AppMessageUnresponse(address string) {
	globalApp.MessageUnresponse(address)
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

func AppRuntimeState() State {
	return globalApp.RuntimeState()
}

func AppRuntimeLaunch() {
	globalApp.RuntimeLaunch()
}

func AppRuntimeWait() {
	globalApp.RuntimeWait()
}

func AppRuntimeExit() {
	globalApp.RuntimeExit()
}
