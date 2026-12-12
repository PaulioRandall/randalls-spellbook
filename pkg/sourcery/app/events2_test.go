package app

import (
//"testing"

// "github.com/stretchr/testify/require"
)

func testListener(a, b, c string) {
	// Meh
}

/*
func Test_On_1_____(t *testing.T) {
	// Registers event listener.

	a := New()
	a.EventOn2("bob", "clicked", func(_ EventData) {
		// Meh
	})

	require.Equal(t, 1, len(a.eventListeners2))

	key := listenerKey2{
		nameSpace: "bob",
		eventType: "clicked",
	}
	entry, found := a.eventListeners2[key]

	require.Equal(t, true, found)
	require.NotNil(t, entry.listener)
	require.Equal(t, false, entry.removeOnDispatch)
}

func Test_On_2_____(t *testing.T) {
	// Panics when a key is used more than once.

	a := New()

	a.EventOn2("bob", "clicked", testEventListener)
	require.Panics(t, func() {
		a.EventOn2("bob", "clicked", testEventListener)
	})
}

func Test_Once_1_____(t *testing.T) {
	// Registers event listener.

	a := New()

	a.EventOnce2("bob", "clicked", func(_ EventData) {
		// Meh
	})

	require.Equal(t, 1, len(a.eventListeners2))

	key := listenerKey2{
		nameSpace: "bob",
		eventType: "clicked",
	}
	entry, found := a.eventListeners2[key]

	require.Equal(t, true, found)
	require.NotNil(t, entry.listener)
	require.Equal(t, true, entry.removeOnDispatch)
}

func Test_Off_1_____(t *testing.T) {
	// Removes event listener.

	a := New()

	key := listenerKey2{
		nameSpace: "bob",
		eventType: "clicked",
	}
	a.eventListeners2[key] = listenerValue2{}

	a.EventOff2("bob", "clicked")
	require.Equal(t, 0, len(a.eventListeners2))
}

func Test_Off_2_____(t *testing.T) {
	// Removes event listeners by name space.

	a := New()

	key1 := listenerKey2{
		nameSpace: "bob",
		eventType: "clicked",
	}
	a.eventListeners2[key1] = listenerValue2{}

	key2 := listenerKey2{
		nameSpace: "bob",
		eventType: "hovered",
	}
	a.eventListeners2[key2] = listenerValue2{}

	a.EventOff2("bob", "")
	require.Equal(t, 0, len(a.eventListeners2))
}

func Test_Off_3_____(t *testing.T) {
	// Removes event listeners by event type.

	a := New()

	key1 := listenerKey2{
		nameSpace: "bob",
		eventType: "clicked",
	}
	a.eventListeners2[key1] = listenerValue2{}

	key2 := listenerKey2{
		nameSpace: "alice",
		eventType: "clicked",
	}
	a.eventListeners2[key2] = listenerValue2{}

	a.EventOff("", "clicked")
	require.Equal(t, 0, len(a.eventListeners2))
}

func Test_Emit_1_____(t *testing.T) {
	// Tests a running event bus.


	   a := New()

	   var aliceArg any
	   aliceDone := make(chan bool)

	   	a.EventOn2("alice", "clicked", func(ev eventData) {
	   		aliceArg, _ = ev.Arg[string](0)
	   		close(aliceDone)
	   	})

	   var bobArg any
	   bobDone := make(chan bool)

	   	a.EventOn2("bob", "clicked", func(ev eventData) {
	   		bobArg, _ = ev.Arg[string](0)
	   		close(bobDone)
	   	})

	   a.Event("clicked", "123")

	   <-aliceDone
	   <-bobDone

	   require.Equal(t, "123", aliceArg)
	   require.Equal(t, "123", bobArg)

}
*/
