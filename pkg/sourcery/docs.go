// Package sourcery is a webview-based desktop application
// framework designed to be dot imported.
//
// This package builds on top of existing Go webview
// packages and interface. Clone or fork the code and
// import your preferred library as 'engine' within the
// './webview.go' file.
//
// There is no App struct, only package functions and a
// single enum type. This allows all features to be used
// from anywhere you import sourcery. Everything is
// prefixed with 'App' so naming conflicts are unlikely:
//
//	. "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
//
// Design:
//   - Only the frontend can receive events (see frontend API).
//   - Only the backend can receive requests (created via [AppRespond]).
//   - Both frontend and backend can dispatch events and make requests.
//   - The frontend entry point is the base URL of the server, i.e. '/' (see [AppServerHost]).
//   - Backend functions are not bound to the webview allowing you to map any string as the function's JS name (address).
//   - Frontend tool decisions are mostly yours, as long as it can be statically served via [AppServerHandler] or [AppServerFunc] (e.g. static Svelte build served via embedded folder).
//
// Frontend API:
//   - AppEventOn - subscribes a listener to an event type.
//   - AppEventOnce - subscribes a listener to an event type and unsubscribe it after its first message.
//   - AppEventOff - unsubscribes a listener from an event type.
//   - AppEvent - call listeners for an event type.
//   - AppRequest - call a backend Go function that may return a single value. Use 'await' or 'then' to access the result.
package sourcery
