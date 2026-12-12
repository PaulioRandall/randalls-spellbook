package app

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

var testHttpHandler = func(w http.ResponseWriter, r *http.Request) {
	// Meh
}

func Test_Serve_1(t *testing.T) {
	// Implicitly tests ServerHandler function too.
	// Registers http handler.
	a := New()

	a.ServerFunc("/", testHttpHandler)

	require.Equal(t, 1, len(a.serverHandlers))
	_, found := a.serverHandlers["/"]
	require.Equal(t, true, found)
}

func Test_Serve_2(t *testing.T) {
	// Implicitly tests ServerHandler function too.
	// Panics when path used more than once.
	a := New()

	a.ServerFunc("/", testHttpHandler)
	require.Panics(t, func() {
		a.ServerFunc("/", testHttpHandler)
	})
}

func Test_server_1(t *testing.T) {
	// Does server workflow work.

	a := New()
	a.errorQueue.Halt()

	a.ServerFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Meh
	})

	a.setupServer()
	require.Equal(t, 0, a.errorQueue.Size())

	go a.runServer()

	_, reqErr := http.Get("http://" + a.ServerHost())
	require.NoError(t, reqErr)

	a.shutdownServer()

	require.Equal(t, 0, a.errorQueue.Size())
}
