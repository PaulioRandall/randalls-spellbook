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

type Server struct {
	mutex  sync.RWMutex
	states *synk.TrafficControl
	mux    *http.ServeMux
	host   string
	server *http.Server
}

func New() *Server {
	return &Server{
		states: synk.NewTrafficControl(
			"host",
			"started",
			"stopped",
			"shutdown",
		),
		mux: http.NewServeMux(),
	}
}

func (sv *Server) Handler(path string, handler http.Handler) {
	sv.mutex.RLock()
	defer sv.mutex.RUnlock()

	sv.mux.Handle(path, handler)
}

func (sv *Server) HandlerFunc(path string, handler http.HandlerFunc) {
	sv.mutex.RLock()
	defer sv.mutex.RUnlock()

	sv.mux.Handle(path, http.HandlerFunc(handler))
}

func (sv *Server) Host() string {
	sv.mutex.RLock()
	defer sv.mutex.RUnlock()

	return sv.host
}

func (sv *Server) Start() {
	go func() {
		if e := sv.Run(); e != nil {
			log.Println(e)
		}
	}()
}

func (sv *Server) Run() error {
	sv.mutex.Lock()
	defer sv.mutex.Unlock()

	if sv.states.AnyGreens("started") {
		panic("Server already started")
	}

	defer func() {
		sv.host = ""
		sv.server = nil

		sv.states.SetGreen()
	}()

	// Create listener on a random loopback port.
	listener, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}

	sv.host = listener.Addr().(*net.TCPAddr).String()
	sv.states.SetGreen("host")

	sv.server = &http.Server{
		// TODO: Needs tuning. No idea what is suitable!
		Handler:           sv.mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       20 * time.Second,
		MaxHeaderBytes:    16 << 10, // 16 KiB
	}

	return sv.runUnlocked(listener)
}

func (sv *Server) runUnlocked(listener net.Listener) (e error) {
	defer sv.states.SetGreen("stopped")
	sv.states.SetGreen("started")

	defer sv.mutex.Lock()
	sv.mutex.Unlock()

	sv.server.Serve(listener)
	if errors.Is(e, http.ErrServerClosed) {
		e = nil
	}

	return e
}

func (sv *Server) WaitForHost() string {
	sv.states.WaitForGreen("host")
	return sv.host
}

func (sv *Server) WaitForStarted() {
	sv.states.WaitForGreen("started")
}

func (sv *Server) WaitForStopped() {
	sv.states.WaitForGreen("stopped")
}

func (sv *Server) WaitForShutdown() {
	sv.states.WaitForGreen("shutdown")
}

func (sv *Server) Shutdown() error {
	sv.mutex.RLock()
	defer sv.mutex.RUnlock()

	if sv.server != nil {
		sv.states.WaitForGreen("started")
		return sv.server.Close()
	} else {
		sv.states.SetGreen()
	}

	return nil
}
