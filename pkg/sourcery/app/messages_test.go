package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func emptyHandler(_ MessageData) (any, error) {
	// Meh
	return nil, nil
}

func Test_MessageResponse_1(t *testing.T) {
	// Registers message handler.

	a := New()

	a.MessageResponse("abc", emptyHandler)

	require.Equal(t, 1, len(a.messageHandlers))
	_, found := a.messageHandlers["abc"]
	require.Equal(t, true, found)
}

func Test_MessageResponse_2(t *testing.T) {
	// Panics when address used more than once.

	a := New()

	a.MessageResponse("abc", emptyHandler)
	require.Panics(t, func() {
		a.MessageResponse("abc", emptyHandler)
	})
}

func Test_MessageUnresponse_1(t *testing.T) {
	// Unregisters message handler.

	a := New()

	a.messageHandlers["abc"] = emptyHandler
	a.MessageUnresponse("abc")
	require.Equal(t, 0, len(a.messageHandlers))
}

func Test_Message_1(t *testing.T) {
	// Responds to a message request.

	a := New()

	a.MessageResponse("abc", func(msg MessageData) (any, error) {
		v, _ := msg.Arg[string](0)
		return v, nil
	})

	arg0 := "Hello Joe. Lisa needs braces."
	result, e := a.Message("abc", arg0)

	require.NoError(t, e)
	require.Equal(t, arg0, result)
}
