package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func emptyHandler() (any, error) {
	// Meh
	return nil, nil
}

func Test_BackendHandle_1(t *testing.T) {
	// Registers backend handler.

	a := New()

	a.BackendHandle("abc", emptyHandler)

	require.Equal(t, 1, len(a.backendHandlers))
	_, found := a.backendHandlers["abc"]
	require.Equal(t, true, found)
}

func Test_BackendHandle_2(t *testing.T) {
	// Panics when address used more than once.

	a := New()

	a.BackendHandle("abc", emptyHandler)
	require.Panics(t, func() {
		a.BackendHandle("abc", emptyHandler)
	})
}

func Test_BackendUnhandle_1(t *testing.T) {
	// Unregisters backend handler.

	a := New()

	a.backendHandlers["abc"] = emptyHandler
	a.BackendUnhandle("abc")
	require.Equal(t, 0, len(a.backendHandlers))
}

func Test_Backend_1(t *testing.T) {
	// Responds to a backend request.

	a := New()

	a.BackendHandle("abc", func(v string) string {
		return v
	})

	arg0 := "Hello Joe. Lisa needs braces."
	result, e := a.BackendCall[string]("abc", arg0)

	require.NoError(t, e)
	require.Equal(t, arg0, result)
}
