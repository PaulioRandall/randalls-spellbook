// Package sourcery exposes the API to a global App,
// imported from the app subdirectory.
//
// This convenience package satisfies most use cases of the
// app package. Since its possible to access app functions
// from anywhere, without needing to pass around an App
// instance, user apps can be built highly modular.
package sourcery
