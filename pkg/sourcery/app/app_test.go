package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_OptionDebug_1(t *testing.T) {
	// Enables debug mode.

	app := New()
	app.OptionDebug()

	require.Equal(t, true, app.debug)
}

func Test_OptionTitle_1(t *testing.T) {
	// Sets window title.

	app := New()
	app.OptionTitle("Abc")
	require.Equal(t, "Abc", app.title)
}

func Test_OptionSize_1(t *testing.T) {
	// Sets the window size.

	app := New()
	app.OptionSize(10, 20)

	require.Equal(t, 10, app.width)
	require.Equal(t, 20, app.height)
}
