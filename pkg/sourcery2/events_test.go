package sourcery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_On_1(t *testing.T) {
	// Registers event listener.

	eb := newEventBus(16)
	eb.On("bob", "clicked", func(_ Event) {
		// Meh
	})

	require.Equal(t, 1, len(eb.listeners))

	key := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	entry, found := eb.listeners[key]

	require.Equal(t, true, found)
	require.NotNil(t, entry.listener)
	require.Equal(t, false, entry.removeOnDispatch)
}

func Test_On_2(t *testing.T) {
	// Panics when a key is used more than once.

	eb := newEventBus(16)

	eb.On("bob", "clicked", nil)
	require.Panics(t, func() {
		eb.On("bob", "clicked", nil)
	})
}

func Test_Once_1(t *testing.T) {
	// Registers event listener.

	eb := newEventBus(16)

	eb.Once("bob", "clicked", func(_ Event) {
		// Meh
	})

	require.Equal(t, 1, len(eb.listeners))

	key := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	entry, found := eb.listeners[key]

	require.Equal(t, true, found)
	require.NotNil(t, entry.listener)
	require.Equal(t, true, entry.removeOnDispatch)
}

func Test_Off_1(t *testing.T) {
	// Removes event listener.

	eb := newEventBus(16)

	key := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	eb.listeners[key] = listenerValue{}

	eb.Off("bob", "clicked")
	require.Equal(t, 0, len(eb.listeners))
}

func Test_Off_2(t *testing.T) {
	// Removes event listeners by name space.

	eb := newEventBus(16)

	key1 := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	eb.listeners[key1] = listenerValue{}

	key2 := listenerKey{
		nameSpace: "bob",
		eventType: "hovered",
	}
	eb.listeners[key2] = listenerValue{}

	eb.Off("bob", "")
	require.Equal(t, 0, len(eb.listeners))
}

func Test_Off_3(t *testing.T) {
	// Removes event listeners by event type.

	eb := newEventBus(16)

	key1 := listenerKey{
		nameSpace: "bob",
		eventType: "clicked",
	}
	eb.listeners[key1] = listenerValue{}

	key2 := listenerKey{
		nameSpace: "alice",
		eventType: "clicked",
	}
	eb.listeners[key2] = listenerValue{}

	eb.Off("", "clicked")
	require.Equal(t, 0, len(eb.listeners))
}
