package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_1(t *testing.T) {
	sv := New()

	sv.HandlerFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Meh
	})

	go func() {
		e := sv.Run()
		require.NoError(t, e)
	}()

	sv.WaitForStarted()

	_, e := http.Get("http://" + sv.Host())
	require.NoError(t, e)

	e = sv.Shutdown()
	require.NoError(t, e)

	sv.WaitForShutdown()
}
