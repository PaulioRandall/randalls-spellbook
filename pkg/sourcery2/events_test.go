package sourcery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_On_1(t *testing.T) {
	// Registers event listener.

	a := NewApp()
	a.On("bob", "clicked", func(_ Event) {
		// Meh
	})

	require.Equal(t, 1, len(a.eventListeners))

	key := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	entry, found := a.eventListeners[key]

	require.Equal(t, true, found)
	require.NotNil(t, entry.listener)
	require.Equal(t, false, entry.removeOnDispatch)
}

func Test_On_2(t *testing.T) {
	// Panics when a key is used more than once.

	a := NewApp()

	a.On("bob", "clicked", nil)
	require.Panics(t, func() {
		a.On("bob", "clicked", nil)
	})
}

func Test_Once_1(t *testing.T) {
	// Registers event listener.

	a := NewApp()

	a.Once("bob", "clicked", func(_ Event) {
		// Meh
	})

	require.Equal(t, 1, len(a.eventListeners))

	key := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	entry, found := a.eventListeners[key]

	require.Equal(t, true, found)
	require.NotNil(t, entry.listener)
	require.Equal(t, true, entry.removeOnDispatch)
}

func Test_Off_1(t *testing.T) {
	// Removes event listener.

	a := NewApp()

	key := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	a.eventListeners[key] = listenerValue{}

	a.Off("bob", "clicked")
	require.Equal(t, 0, len(a.eventListeners))
}

func Test_Off_2(t *testing.T) {
	// Removes event listeners by name space.

	a := NewApp()

	key1 := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	a.eventListeners[key1] = listenerValue{}

	key2 := listenerKey{
		nameSpace: "bob",
		eventType: "hovered",
	}
	a.eventListeners[key2] = listenerValue{}

	a.Off("bob", "")
	require.Equal(t, 0, len(a.eventListeners))
}

func Test_Off_3(t *testing.T) {
	// Removes event listeners by event type.

	a := NewApp()

	key1 := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	a.eventListeners[key1] = listenerValue{}

	key2 := listenerKey{
		nameSpace: "alice",
		eventType: "clicked",
	}
	a.eventListeners[key2] = listenerValue{}

	a.Off("", "clicked")
	require.Equal(t, 0, len(a.eventListeners))
}

func Test_Emit_1(t *testing.T) {
	// Tests a running event bus.

	a := NewApp()

	var aliceArg any
	aliceDone := make(chan bool)
	a.On("alice", "clicked", func(ev Event) {
		aliceArg, _ = ev.Arg[string](0)
		close(aliceDone)
	})

	var bobArg any
	bobDone := make(chan bool)
	a.On("bob", "clicked", func(ev Event) {
		bobArg, _ = ev.Arg[string](0)
		close(bobDone)
	})

	a.Emit("clicked", "123")

	<-aliceDone
	<-bobDone

	require.Equal(t, "123", aliceArg)
	require.Equal(t, "123", bobArg)
}
