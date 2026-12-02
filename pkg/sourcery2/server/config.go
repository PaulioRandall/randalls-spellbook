package server

import (
	"maps"
	"net"
	"net/http"
	"time"
)

// ServerConfig is a builder for creater a [Server].
type ServerConfig struct {
	endpoints map[string]http.Handler
}

// NewServerConfig returns a new empty server config.
func NewServerConfig() *ServerConfig {
	return &ServerConfig{
		endpoints: map[string]http.Handler{},
	}
}

// Handle adds a http.Handler as an endpoint to the
// server. Panic ensues if the path is already assigned a
// handler.
func (svc *ServerConfig) Handle(path string, handler http.Handler) {
	if handler == nil {
		panic("HTTP handler is nil: " + path)
	}

	if _, ok := svc.endpoints[path]; ok {
		panic("HTTP handler already exists for path: " + path)
	}

	svc.endpoints[path] = handler
}

// HandleFunc passes handler to [Server.Handle] as a
// http.HandlerFunc instead.
func (svc *ServerConfig) HandleFunc(path string, handler http.HandlerFunc) {
	svc.Handle(path, http.HandlerFunc(handler))
}

// Handlers returns a copy of the endpoint map.
func (svc *ServerConfig) Handlers() map[string]http.Handler {
	return maps.Clone(svc.endpoints)
}

// NewServer returns a new server.
func (svc *ServerConfig) NewServer() (*Server, error) {
	// Create listener on a random loopback port.
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, e
	}

	sv := Server{
		listener: listener,
		server:   svc.createHttpServer(),
		addr:     listener.Addr().(*net.TCPAddr).String(),
	}

	return &sv, nil
}

func (svc *ServerConfig) createHttpServer() *http.Server {
	mux := http.NewServeMux()

	for path, handler := range maps.Clone(svc.endpoints) {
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
