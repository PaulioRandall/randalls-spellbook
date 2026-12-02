package messages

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

	mb := NewMessageBus()

	mb.Respond("abc", emptyHandler)

	require.Equal(t, 1, len(mb.handlers))
	_, found := mb.handlers["abc"]
	require.Equal(t, true, found)
}

func Test_Respond_2(t *testing.T) {
	// Panics when address used more than once.

	mb := NewMessageBus()

	mb.Respond("abc", emptyHandler)
	require.Panics(t, func() {
		mb.Respond("abc", emptyHandler)
	})
}

func Test_Resign_1(t *testing.T) {
	// Registers message handler.

	mb := NewMessageBus()

	mb.handlers["abc"] = emptyHandler
	mb.Resign("abc")
	require.Equal(t, 0, len(mb.handlers))
}

/*
func Test_Request_1(t *testing.T) {
	// Request for response.

	mb := NewMessageBus()

	mb.handlers["abc"] = func(msg Message) (any, error) {
		r, _ := msg.Arg[string](0)
		return r, nil
	}

	arg0 := "Hello Joe. Lisa needs braces."
	result, e := mb.Request("abc", arg0)
	require.NoError(t, e)
	require.Equal(t, arg0, result)
}
*/
