package sourcery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Debug_1(t *testing.T) {
	// Enables debug mode.

	app := makeApplication()
	app.Debug(true)

	require.Equal(t, true, app.debug)
}

func Test_Title_1(t *testing.T) {
	// Sets title.

	app := makeApplication()
	app.Title("Abc")
	require.Equal(t, "Abc", app.title)
}

func Test_Size_1(t *testing.T) {
	// Sets size.

	app := makeApplication()
	app.Size(10, 20)

	require.Equal(t, 10, app.width)
	require.Equal(t, 20, app.height)
}
