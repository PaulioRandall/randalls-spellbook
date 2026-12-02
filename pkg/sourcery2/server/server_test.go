package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

var testHttpHandler = func(w http.ResponseWriter, r *http.Request) {
	// Meh
}

func Test_Serve_1(t *testing.T) {
	// Implicitly tests ServeHandler function too.
	// Registers http handler.
	s := NewServer()

	s.HandleFunc("/", testHttpHandler)

	require.Equal(t, 1, len(s.endpoints))
	_, found := s.endpoints["/"]
	require.Equal(t, true, found)
}

func Test_Serve_2(t *testing.T) {
	// Implicitly tests ServeHandler function too.
	// Panics when path used more than once.
	s := NewServer()

	s.HandleFunc("/", testHttpHandler)
	require.Panics(t, func() {
		s.HandleFunc("/", testHttpHandler)
	})
}

func Test_server_1(t *testing.T) {
	// Does server workflow work.
	sv := NewServer()

	onStartChan := make(chan bool, 1)
	sv.OnStart(func(url string) {
		onStartChan <- true
	})

	handlerChan := make(chan bool, 1)
	sv.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlerChan <- true
	})

	var e error
	stoppedChan := make(chan bool, 1)
	go func() {
		// Blocks until sv.Shutdown unless fails to start
		e = sv.Start()
		stoppedChan <- true
	}()

	<-onStartChan
	_, e2 := http.Get("http://" + sv.Address())
	require.NoError(t, e2)
	<-handlerChan

	sv.Shutdown()
	<-stoppedChan

	require.NoError(t, e)
}
