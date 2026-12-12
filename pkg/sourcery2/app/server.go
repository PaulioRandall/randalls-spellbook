package app

import (
	"errors"
	"net"
	"net/http"
	"time"
)

// ServerHandler adds a http.Handler as an endpoint to the
// server. Panic ensues if the path is already assigned a
// handler.
func (a *App) ServerHandler(path string, handler http.Handler) {
	if a.state > StateInit {
		panic("Can't add handlers after app has started: " + path)
	}

	if handler == nil {
		panic("HTTP handler is nil: " + path)
	}

	if _, ok := a.serverHandlers[path]; ok {
		panic("HTTP handler already exists for path: " + path)
	}

	a.serverHandlers[path] = handler
}

// ServerFunc is the same as [App.ServerHandler] except
// it acceps a http.HandlerFunc.
func (a *App) ServerFunc(path string, handler http.HandlerFunc) {
	a.ServerHandler(path, http.HandlerFunc(handler))
}

// ServerHost returns the listeners address, i.e. the
// server's host and port (schemeless root url).
func (a *App) ServerHost() string {
	return a.serverHost
}

func (a *App) setupServer() (e error) {
	// Create listener on a random loopback port.
	a.serverListener, e = net.Listen("tcp4", "127.0.0.1:0")

	if e != nil {
		return e
	}

	a.serverHost = a.serverListener.Addr().(*net.TCPAddr).String()

	mux := http.NewServeMux()
	for path, handler := range a.serverHandlers {
		mux.Handle(path, handler)
	}

	a.server = &http.Server{
		// TODO: Needs tuning. No idea what is suitable!
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       20 * time.Second,
		MaxHeaderBytes:    16 << 10, // 16 KiB
	}

	return nil
}

func (a *App) runServer() {
	e := a.server.Serve(a.serverListener)
	if !errors.Is(e, http.ErrServerClosed) {
		a.Error(e)
	}
	close(a.serverDone)
}

func (a *App) shutdownServer() {
	if a.server != nil {
		a.Error(a.server.Close())
	} else {
		// Needs manual close.
		close(a.serverDone)
	}
}

func (a *App) cleanUpServer() {
	<-a.serverDone

	a.server = nil
	a.serverHost = ""
	a.serverListener = nil
	a.serverHandlers = nil
}
