package sourcery

import (
	"net/http"
)

var globalApp = makeApplication()

// --- Config ---

// Reset resets the global application to its initial empty
// state removing all event handlers, message receivers,
// HTTP handlers, and other options. Panic ensues if the
// global application is currently running.
func (a *application) Reset() {
	if globalApp.running {
		panic("Application can't be reset while running")
	}

	globalApp = makeApplication()
}

// Debug enables or disables debugging.
func Debug(enable bool) {
	globalApp.Debug(enable)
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

func Receive(address string, handler MessageHandler) {
	globalApp.Receive(address, handler)
}

func Resign(address string) {
	globalApp.Resign(address)
}

func Query(address string, args ...any) (any, error) {
	return globalApp.Query(address, args...)
}

func Send(address string, args ...any) {
	globalApp.Send(address, args...)
}

// --- Event System ---

func SetEventQueueSize(size int) {
	globalApp.SetEventQueueSize(size)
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

func Post(eventType string, args ...any) {
	globalApp.Post(eventType, args...)
}

// --- Server ---

func Handler(path string, handler http.Handler) {
	globalApp.Handler(path, handler)
}

func Handle(path string, handler http.HandlerFunc) {
	globalApp.Handle(path, handler)
}

func HasEndpoints() bool {
	return globalApp.HasEndpoints()
}

func OnServerStart(callback func(addr string)) {
	globalApp.OnServerStart(callback)
}

func ServerAddress() string {
	return globalApp.ServerAddress()
}

// --- Application ---

// Start starts the global application and blocks until it
// exits. Panic ensues if the global application is already
// running.
func Start() error {
	return globalApp.Start()
}

// Shutdown terminates the global application causing
// [Start] to return. Does nothing if the global
// application is not running.
func Shutdown() {
	globalApp.Shutdown()
}
