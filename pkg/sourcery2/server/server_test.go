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
	svc := NewServerConfig()

	svc.HandleFunc("/", testHttpHandler)

	require.Equal(t, 1, len(svc.endpoints))
	_, found := svc.endpoints["/"]
	require.Equal(t, true, found)
}

func Test_Serve_2(t *testing.T) {
	// Implicitly tests ServeHandler function too.
	// Panics when path used more than once.
	svc := NewServerConfig()

	svc.HandleFunc("/", testHttpHandler)
	require.Panics(t, func() {
		svc.HandleFunc("/", testHttpHandler)
	})
}

func Test_server_1(t *testing.T) {
	// Does server workflow work.

	svc := NewServerConfig()
	svc.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Meh
	})

	sv, setupErr := svc.NewServer()
	require.NoError(t, setupErr)

	var runErr error
	done := make(chan bool, 1)

	go func() {
		// Blocks until svc.Terminate or fails to start
		runErr = sv.Run()
		close(done)
	}()

	_, reqErr := http.Get("http://" + sv.Address())
	require.NoError(t, reqErr)

	sv.Terminate()
	<-done

	require.NoError(t, runErr)
}
