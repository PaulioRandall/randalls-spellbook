package sourcery

import (
	"errors"
	"maps"
	"net"
	"net/http"
	"time"
)

// Handle adds a http.Handler as an endpoint to the
// server. Panic ensues if the path is already assigned a
// handler.
func (a *App) Handle(path string, handler http.Handler) {
	if a.state > AppStateInit {
		panic("Can't add handlers after app has started: " + path)
	}

	if handler == nil {
		panic("HTTP handler is nil: " + path)
	}

	if _, ok := a.serverEndpoints[path]; ok {
		panic("HTTP handler already exists for path: " + path)
	}

	a.serverEndpoints[path] = handler
}

func (a *App) HandleFunc(path string, handler http.HandlerFunc) {
	a.Handle(path, http.HandlerFunc(handler))
}

func (a *App) Handlers() map[string]http.Handler {
	return maps.Clone(a.serverEndpoints)
}

// Address returns the server's schemeless root URL.
func (a *App) Address() string {
	return a.serverAddress
}

func (a *App) setupServer() (e error) {
	// Create listener on a random loopback port.
	a.serverListener, e = net.Listen("tcp4", "127.0.0.1:0")

	if e != nil {
		return e
	}

	a.serverAddress = a.serverListener.Addr().(*net.TCPAddr).String()

	mux := http.NewServeMux()
	for path, handler := range a.serverEndpoints {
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
	a.serverAddress = ""
	a.serverListener = nil
	a.serverEndpoints = nil
}
