package sourcery

import (
	"net/http"
)

var globalApp = NewApp()

// --- Config ---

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

func Wipe() {
	if globalApp.started {
		panic("Can't do that after global app has started")
	}

	globalApp = NewApp()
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

func Preply(address string, handler MessageHandler) {
	globalApp.Preply(address, handler)
}

func Purify(address string) {
	globalApp.Purify(address)
}

func Pend(address string, args ...any) (any, error) {
	return globalApp.Pend(address, args...)
}

func Post(address string, args ...any) {
	globalApp.Post(address, args...)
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

func Serve(path string, handler http.Handler) {
	globalApp.Serve(path, handler)
}

func ServeFunc(path string, handler http.HandlerFunc) {
	globalApp.ServeFunc(path, handler)
}

func Servers() map[string]http.Handler {
	return globalApp.Servers()
}

func ServerAddress() string {
	return globalApp.ServerAddress()
}

func ServerError() error {
	return globalApp.ServerError()
}
