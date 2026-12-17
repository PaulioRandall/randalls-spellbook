package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_1(t *testing.T) {
	HandlerFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Meh
	})

	go func() {
		e := Run()
		require.NoError(t, e)
	}()

	WaitForStarted()

	_, e := http.Get("http://" + Host())
	require.NoError(t, e)

	e = Shutdown()
	require.NoError(t, e)

	WaitForShutdown()
}
