package sourcery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Watch_1(t *testing.T) {
	// Enables debug mode.

	app := NewApp()
	app.Debug()

	require.Equal(t, true, app.debug)
}

func Test_WindowTitle_1(t *testing.T) {
	// Sets window title.

	app := NewApp()
	app.Title("Abc")
	require.Equal(t, "Abc", app.title)
}

func Test_WindowSize_1(t *testing.T) {
	// Sets the window size.

	app := NewApp()
	app.Size(10, 20)

	require.Equal(t, 10, app.width)
	require.Equal(t, 20, app.height)
}
