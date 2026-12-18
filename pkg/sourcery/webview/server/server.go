package server

import (
	"errors"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/PaulioRandall/randalls-spellbook/pkg/synk"
)

var (
	mutex  sync.RWMutex
	states = synk.NewTrafficControl(
		"host",
		"started",
		"stopped",
		"shutdown",
	)

	mux    = http.NewServeMux()
	host   = ""
	server *http.Server
)

func Reset() {
	Shutdown()

	mutex.Lock()
	defer mutex.Unlock()

	states.WaitForGreen("shutdown")
	states.SetRed()
	mux = http.NewServeMux()
}

func Handler(path string, handler http.Handler) {
	mutex.RLock()
	defer mutex.RUnlock()

	mux.Handle(path, handler)
}

func HandlerFunc(path string, handler http.HandlerFunc) {
	mutex.RLock()
	defer mutex.RUnlock()

	mux.Handle(path, http.HandlerFunc(handler))
}

func Host() string {
	mutex.RLock()
	defer mutex.RUnlock()

	return host
}

func Start() {
	go func() {
		if e := Run(); e != nil {
			log.Println(e)
		}
	}()
}

func Run() error {
	mutex.Lock()
	defer mutex.Unlock()

	if states.AnyGreens("started") {
		panic("Server already started")
	}

	defer func() {
		host = ""
		server = nil

		states.SetGreen()
	}()

	// Create listener on a random loopback port.
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}

	host = listener.Addr().(*net.TCPAddr).String()
	states.SetGreen("host")

	server = &http.Server{
		// TODO: Needs tuning. No idea what is suitable!
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       20 * time.Second,
		MaxHeaderBytes:    16 << 10, // 16 KiB
	}

	return runUnlocked(listener)
}

func runUnlocked(listener net.Listener) (e error) {
	defer states.SetGreen("stopped")
	states.SetGreen("started")

	defer mutex.Lock()
	mutex.Unlock()

	server.Serve(listener)
	if errors.Is(e, http.ErrServerClosed) {
		e = nil
	}

	return e
}

func WaitForHost() string {
	states.WaitForGreen("host")
	return host
}

func WaitForStarted() {
	states.WaitForGreen("started")
}

func WaitForStopped() {
	states.WaitForGreen("stopped")
}

func WaitForShutdown() {
	states.WaitForGreen("shutdown")
}

func Shutdown() error {
	mutex.RLock()
	defer mutex.RUnlock()

	if server != nil {
		states.WaitForGreen("started")
		return server.Close()
	} else {
		states.SetGreen()
	}

	return nil
}
