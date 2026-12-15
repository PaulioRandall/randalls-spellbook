// Package sourcery exposes the API to a global App,
// imported from the app subdirectory.
//
// This convenience package satisfies most use cases of the
// app package. Since its possible to access app functions
// from anywhere, without needing to pass around an App
// instance, user apps can be built highly modular.
//
// See the 'app' sub package for more information.
//
// # Global
//
// The global application can be accessed and reset when
// not running.
//
//   - [Application]
//   - [ApplicationReset]
//
// # Window
//
// Window configuration is available. Debug mode can't be
// set once app is running.
//
//   - [AppWindowDebug]
//   - [AppWindowSize]
//   - [AppWindowTitle]
//
// # Server
//
// The server uses standard net/http package types and
// runs on a random loopback port.
//
//   - [AppServerHandler]
//   - [AppServerFunc]
//   - [AppServerHost]
//
// # Backend
//
// The backend system provides synchronous one-to-one
// function-based client-server communication.
//
//   - [AppBackendHandle]
//   - [AppBackendUnhandle]
//   - [AppBackend]
//
// # Frontend
//
// The frontend system provides synchronous frontend
// function calling from the backend.
//
//   - [AppFrontend]
//
// # Events
//
// The event system is asynchronous queue-based one-to-many
// communication (fire and forget).
//
//   - [AppEventOnce]
//   - [AppEventOn]
//   - [AppEventOff]
//   - [AppEvent]
//   - [AppEventAwait]
//
// # Runtime
//
// The app runs on the executing process.
//
//   - [AppRuntimeStart]
//   - [AppRuntimeStop]
//   - [AppRuntimeAwait]
//
// # Errors
//
// The error system is asynchronous and queue-based
// (fire and forget).
//
//   - [AppErrorProcessor]
//   - [AppError]
//   - [AppErrorAwait]
package sourcery
