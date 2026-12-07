package sourcery

import (
	"net/http"
)

var globalApp = NewApp()

// --- App ---

// Error adds an error to the error queue if it's not
// nil. The app will also put internal errors on the
// queue. Use [SetErrorProcessor] to set the handler
// for the queue. By default, errors are logged.
func Error(e error) {
	if e != nil {
		globalApp.Error(e)
	}
}

// SetErrorProcessor sets the function that processes items
// sent to the error queue through [Error].
func SetErrorProcessor(processor func(error)) {
	globalApp.SetErrorProcessor(processor)
}

// Watch enables debug mode.
func Watch() {
	globalApp.Watch()
}

// WindowTitle sets application window title.
func WindowTitle(title string) {
	globalApp.WindowTitle(title)
}

// WindowSize sets the initial size of the application
// window.
func WindowSize(width, height int) {
	globalApp.WindowSize(width, height)
}

// Wipe replaces the global app with a fresh instance.
func Wipe() {
	if globalApp.state == AppStateRunning {
		panic("Can't do that while global app is running")
	}

	globalApp = NewApp()
}

// State returns the state of the global app.
func State() AppState {
	return globalApp.State()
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

// --- Message Bus ---

func Respond(address string, handler MessageHandler) {
	globalApp.Respond(address, handler)
}

func Resign(address string) {
	globalApp.Resign(address)
}

func Request(address string, args ...any) (any, error) {
	return globalApp.Request(address, args...)
}

// --- Event System ---

func On(nameSpace, eventType string, listener EventListener) {
	globalApp.On(nameSpace, eventType, listener)
}

func Once(nameSpace, eventType string, listener EventListener) {
	globalApp.Once(nameSpace, eventType, listener)
}

func Off(nameSpace, eventType string) {
	globalApp.Off(nameSpace, eventType)
}

func Emit(eventType string, args ...any) {
	globalApp.Emit(eventType, args...)
}

// --- Server ---

func Handle(path string, handler http.Handler) {
	globalApp.Handle(path, handler)
}

func HandleFunc(path string, handler http.HandlerFunc) {
	globalApp.HandleFunc(path, handler)
}

func Handlers() map[string]http.Handler {
	return globalApp.Handlers()
}

func Address() string {
	return globalApp.Address()
}
