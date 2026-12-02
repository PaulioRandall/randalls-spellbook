package sourcery

import (
	"maps"
	"net"
	"net/http"
	"time"
)

type serverConfig struct {
	endpoints map[string]http.Handler
}

// newServerConfig returns a new empty server config.
func newServerConfig() *serverConfig {
	return &serverConfig{
		endpoints: map[string]http.Handler{},
	}
}

// Serve adds a http.Handler as an endpoint to the
// server. Panic ensues if the path is already assigned a
// handler.
func (svc *serverConfig) Serve(path string, handler http.Handler) {
	if handler == nil {
		panic("HTTP handler is nil: " + path)
	}

	if _, ok := svc.endpoints[path]; ok {
		panic("HTTP handler already exists for path: " + path)
	}

	svc.endpoints[path] = handler
}

func (svc *serverConfig) ServeFunc(path string, handler http.HandlerFunc) {
	svc.Serve(path, http.HandlerFunc(handler))
}

func (svc *serverConfig) Servers() map[string]http.Handler {
	return maps.Clone(svc.endpoints)
}

// NewServer returns a new server.
func (svc *serverConfig) NewServer() (*server, error) {
	// Create listener on a random loopback port.
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return nil, e
	}

	sv := server{
		listener: listener,
		server:   svc.createHttpServer(),
		addr:     listener.Addr().(*net.TCPAddr).String(),
	}

	return &sv, nil
}

func (svc *serverConfig) createHttpServer() *http.Server {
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
