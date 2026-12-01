package server

import (
	"fmt"
	"maps"
	"net"
	"net/http"
	"time"
)

// TODO: Needs mutex?

// Server is an adapter for a HTTP server.
type Server struct {
	endpoints map[string]http.Handler
	started   bool
	stopped   bool
	onStart   func(addr string)
	listener  net.Listener
	addr      string
	server    *http.Server
}

// NewServer returns a new empty server.
func NewServer() *Server {
	return &Server{
		endpoints: map[string]http.Handler{},
	}
}

func (sv *Server) panicIfNotStarted() {
	if !sv.started {
		panic("Can't do that until started")
	}
}

func (sv *Server) panicIfStarted() {
	if sv.started {
		panic("Can't do that after being started")
	}
}

func (sv *Server) panicIfStopped() {
	if sv.stopped {
		panic("Can't do that after being stopped")
	}
}

// Handler adds a http.Handler as an endpoint to the
// server. Panic ensues if the path is already assigned a
// handler.
func (sv *Server) Handler(path string, handler http.Handler) {
	sv.panicIfStarted()

	if handler == nil {
		err := fmt.Sprintf(
			"HTTP handler already is nil: %s",
			path,
		)
		panic(err)
	}

	if _, ok := sv.endpoints[path]; ok {
		err := fmt.Sprintf(
			"HTTP handler already exists for path: %s",
			path,
		)
		panic(err)
	}

	sv.endpoints[path] = handler
}

// Handle is the same as [Server.Handler] except it accepts
// a http.HandlerFunc instead.
func (sv *Server) Handle(path string, handler http.HandlerFunc) {
	sv.panicIfStarted()
	sv.Handler(path, http.HandlerFunc(handler))
}

// HasEndpoints returns true if at least one endpoint has
// been added.
func (sv *Server) HasEndpoints() bool {
	return len(sv.endpoints) > 0
}

// OnStart sets the handler to be called just before the
// server begins serving. The unschemed address is the only
// parameter.
func (sv *Server) OnStart(callback func(addr string)) {
	sv.panicIfStarted()
	sv.onStart = callback
}

// Address returns the unschemed URL of the hosted
// server.
func (sv *Server) Address() string {
	sv.panicIfStopped()
	return sv.addr
}

// Start sets up and starts running the server. An error is
// returned if setup or listen operations return an error.
func (sv *Server) Start() (e error) {
	sv.panicIfStarted()
	sv.panicIfStopped()

	sv.started = true

	// Create listener on a random loopback port.
	sv.listener, e = net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return
	}

	sv.addr = sv.listener.Addr().(*net.TCPAddr).String()
	sv.server = createHttpServer(sv.endpoints)

	if sv.onStart != nil {
		sv.onStart(sv.addr)
	}
	sv.server.Serve(sv.listener)

	return
}

// Shutdown stops the server and cleans up. The server
// cannot be used again.
func (sv *Server) Shutdown() error {
	sv.panicIfNotStarted()

	if sv.stopped {
		return nil
	}

	sv.stopped = true

	e := sv.server.Close()
	sv.server = nil
	sv.listener = nil
	sv.addr = ""

	return e
}

func createHttpServer(handlers map[string]http.Handler) *http.Server {
	mux := http.NewServeMux()

	for path, handler := range maps.Clone(handlers) {
		mux.Handle(path, handler)
	}

	return &http.Server{
		// TODO: Needs tuning. No idea what is suitable!
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       20 * time.Second,
		MaxHeaderBytes:    16 << 10, // 16 KiB
	}
}
