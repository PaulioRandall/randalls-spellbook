package sourcery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func emptyHandler(_ Message) (any, error) {
	// Meh
	return nil, nil
}

func Test_Respond_1(t *testing.T) {
	// Registers message handler.

	a := NewApp()

	a.Respond("abc", emptyHandler)

	require.Equal(t, 1, len(a.messageHandlers))
	_, found := a.messageHandlers["abc"]
	require.Equal(t, true, found)
}

func Test_Respond_2(t *testing.T) {
	// Panics when address used more than once.

	a := NewApp()

	a.Respond("abc", emptyHandler)
	require.Panics(t, func() {
		a.Respond("abc", emptyHandler)
	})
}

func Test_Resign_1(t *testing.T) {
	// Registers message handler.

	a := NewApp()

	a.messageHandlers["abc"] = emptyHandler
	a.Resign("abc")
	require.Equal(t, 0, len(a.messageHandlers))
}

func Test_Request_1(t *testing.T) {
	// Responds to a request.

	a := NewApp()

	a.Respond("abc", func(msg Message) (any, error) {
		v, _ := msg.Arg[string](0)
		return v, nil
	})

	arg0 := "Hello Joe. Lisa needs braces."
	result, e := a.Request("abc", arg0)

	require.NoError(t, e)
	require.Equal(t, arg0, result)
}
