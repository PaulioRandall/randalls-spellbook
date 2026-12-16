package server

import (
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/PaulioRandall/randalls-spellbook/pkg/waitex"
)

var (
	nutex  = waitex.New("started", "finished")
	mux    = http.NewServeMux()
	host   string
	server *http.Server
)

func Reset() {
	Shutdown()
	nutex.WaitFor("finished")

	nutex.AddOrReset("started", "finished")
	mux = http.NewServeMux()
}

func Handler(path string, handler http.Handler) {
	mux.Handle(path, handler)
}

func HandlerFunc(path string, handler http.HandlerFunc) {
	mux.Handle(path, http.HandlerFunc(handler))
}

func Host() string {
	return host
}

func Run() error {
	defer func() {
		host = ""
		server = nil

		nutex.Met("started", "finished")
	}()

	// Create listener on a random loopback port.
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}

	host = listener.Addr().(*net.TCPAddr).String()

	server = &http.Server{
		// TODO: Needs tuning. No idea what is suitable!
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       20 * time.Second,
		MaxHeaderBytes:    16 << 10, // 16 KiB
	}

	nutex.Met("started")
	e = server.Serve(listener)
	if errors.Is(e, http.ErrServerClosed) {
		e = nil
	}

	return e
}

func WaitForStart() {
	nutex.WaitFor("started")
}

func WaitForShutdown() {
	nutex.WaitFor("finished")
}

func Shutdown() error {
	nutex.WaitFor("started")
	if server != nil {
		return server.Close()
	}
	return nil
}
