package sourcery

import (
	"context"
	"errors"
	"net"
	"net/http"
)

type serverState int

const (
	stateNotStarted serverState = iota
	stateStarted
	stateStopped
)

// server is an adapter for a HTTP server.
type server struct {
	state    serverState
	listener net.Listener
	server   *http.Server
	addr     string
}

// Address returns the server's shcemeless root URL.
func (sv *server) Address() string {
	return sv.addr
}

// Run starts the server and blocks until terminated.
// Since [server] is a single use object, run may only be
// called once with subsequent calls causing panic; create
// a new server to run again.
func (sv *server) Run() error {
	if sv.state > stateNotStarted {
		panic("Server already running: " + sv.addr)
	}

	sv.state = stateStarted
	e := sv.server.Serve(sv.listener)

	if errors.Is(e, http.ErrServerClosed) {
		return nil
	}
	return e
}

// Terminate performs a an immediate and unapologetic
// shutdown. Ignored if already shutting down.
func (sv *server) Terminate() error {
	if sv.state >= stateStopped {
		return nil
	}

	sv.state = stateStopped
	return sv.server.Close()
}

// Shutdown performs a graceful shutdown. Ignored if
// already shutting down.
func (sv *server) Shutdown(ctx context.Context) error {
	if sv.state >= stateStopped {
		return nil
	}

	sv.state = stateStopped
	return sv.server.Shutdown(ctx)
}
