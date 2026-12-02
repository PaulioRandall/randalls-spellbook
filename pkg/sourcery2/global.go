package sourcery

import (
	"net/http"
)

var globalApp = makeApplication()

// --- Config ---

// Reset resets the global application to its initial empty
// state. Panic ensues if the global application is
// currently running.
func Reset() {
	if globalApp.running {
		panic("Application can't be reset while running")
	}

	globalApp = makeApplication()
}

// Debug enables or disables debugging.
func Debug() {
	globalApp.Debug()
}

// Title sets application title.
func Title(title string) {
	globalApp.Title(title)
}

// Size sets the initial size of the application
// window.
func Size(width, height int) {
	globalApp.Size(width, height)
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

func Post(address string, args ...any) {
	globalApp.Post(address, args...)
}

// --- Event System ---

func PostBuffer(size int) {
	globalApp.PostBuffer(size)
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

func ServerAddress() string {
	return globalApp.ServerAddress()
}

func ServerError() error {
	return globalApp.ServerError()
}

// --- Application ---

// Run starts the global application and blocks until it
// exits. Panic ensues if the global application is already
// running.
func Run() {
	globalApp.Run()
}

// Terminate terminates the global application causing
// [Run] to return. Does nothing if the global
// application is not running.
func Terminate() {
	globalApp.Terminate()
}

func WaitForTermination() {
	globalApp.WaitForTermination()
}
