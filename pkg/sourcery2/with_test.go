package sourcery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_WithDebug_1(t *testing.T) {
	// Enables debug mode.
	Reset()

	WithDebug(true)
	require.Equal(t, true, globalApp.debug)
}

func Test_WithTitle_1(t *testing.T) {
	// Sets title.
	Reset()

	WithTitle("Abc")
	require.Equal(t, "Abc", globalApp.title)
}

func Test_WithSize_1(t *testing.T) {
	// Sets size.
	Reset()

	WithSize(10, 20)
	require.Equal(t, 10, globalApp.width)
	require.Equal(t, 20, globalApp.height)
}
