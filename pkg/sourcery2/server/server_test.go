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
	Reset()

	Serve("/", testHttpHandler)

	require.Equal(t, 1, len(serverHandlers))
	_, found := serverHandlers["/"]
	require.Equal(t, true, found)
}

func Test_Serve_2(t *testing.T) {
	// Implicitly tests ServeHandler function too.
	// Panics when path used more than once.
	Reset()

	Serve("/", testHttpHandler)
	require.Panics(t, func() {
		Serve("/", testHttpHandler)
	})
}

func Test_server_1(t *testing.T) {
	// Does server workflow work.
	Reset()

	called := false
	Serve("/", func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	e := setupServer()
	require.NoError(t, e)

	done := make(chan bool)
	go func() {
		startServer()
		done <- true
	}()

	_, e = http.Get(serverBaseUrl)
	require.NoError(t, e)
	require.Equal(t, true, called)

	stopServer()
	<-done
	destroyServer()
}
