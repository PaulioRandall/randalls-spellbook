package sourcery

import (
	"net/http"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/app"
)

type AppState = app.State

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

// --- Backend ---

func AppBackendCall[T any](address string, args ...any) (T, error) {
	return globalApp.BackendCall[T](address, args...)
}

func AppBackendHandle(address string, handler any) {
	globalApp.BackendHandle(address, handler)
}

func AppBackendUnhandle(address string) {
	globalApp.BackendUnhandle(address)
}

// --- Frontend ---

func AppFrontendCall[T any](funcName string, args ...any) (T, error) {
	return globalApp.FrontendCall[T](funcName, args...)
}

// --- Events ---

func AppEvent(eventType string, args ...any) {
	globalApp.Event(eventType, args...)
}

func AppEventAwait(eventType string, args ...any) {
	globalApp.EventAwait(eventType, args...)
}

func AppEventOff(nameSpace, eventType string) {
	globalApp.EventOff(nameSpace, eventType)
}

func AppEventOn(nameSpace, eventType string, listener any) {
	globalApp.EventOn(nameSpace, eventType, listener)
}

func AppEventOnce(nameSpace, eventType string, listener any) {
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
