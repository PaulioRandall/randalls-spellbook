package server

import (
	"errors"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/PaulioRandall/randalls-spellbook/pkg/trafficlights"
)

var (
	mutex   sync.RWMutex
	signals = trafficlights.NewSignalSet(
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

	signals.WaitForGreen("shutdown")
	signals.SetRed()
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

	if signals.AnyGreens("started") {
		panic("Server already started")
	}

	defer func() {
		host = ""
		server = nil

		signals.SetGreen()
	}()

	// Create listener on a random loopback port.
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}

	host = listener.Addr().(*net.TCPAddr).String()
	signals.SetGreen("host")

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
	defer signals.SetGreen("stopped")
	signals.SetGreen("started")

	defer mutex.Lock()
	mutex.Unlock()

	server.Serve(listener)
	if errors.Is(e, http.ErrServerClosed) {
		e = nil
	}

	return e
}

func WaitForHost() string {
	signals.WaitForGreen("host")
	return host
}

func WaitForStarted() {
	signals.WaitForGreen("started")
}

func WaitForStopped() {
	signals.WaitForGreen("stopped")
}

func WaitForShutdown() {
	signals.WaitForGreen("shutdown")
}

func Shutdown() error {
	mutex.RLock()
	defer mutex.RUnlock()

	if server != nil {
		signals.WaitForGreen("started")
		return server.Close()
	} else {
		signals.SetGreen()
	}

	return nil
}
