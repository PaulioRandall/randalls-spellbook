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
	// Implicitly tests ServeHandler function too.
	// Registers http handler.
	a := New()

	a.HandleFunc("/", testHttpHandler)

	require.Equal(t, 1, len(a.serverEndpoints))
	_, found := a.serverEndpoints["/"]
	require.Equal(t, true, found)
}

func Test_Serve_2(t *testing.T) {
	// Implicitly tests ServeHandler function too.
	// Panics when path used more than once.
	a := New()

	a.HandleFunc("/", testHttpHandler)
	require.Panics(t, func() {
		a.HandleFunc("/", testHttpHandler)
	})
}

func Test_server_1(t *testing.T) {
	// Does server workflow work.

	a := New()
	a.errorQueue.Halt()

	a.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Meh
	})

	a.setupServer()
	require.Equal(t, 0, a.errorQueue.Size())

	go a.runServer()

	_, reqErr := http.Get("http://" + a.Host())
	require.NoError(t, reqErr)

	a.shutdownServer()

	require.Equal(t, 0, a.errorQueue.Size())
}
