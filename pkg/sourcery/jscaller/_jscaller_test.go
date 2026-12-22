package jscaller

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/synk"
)

func Test_JsCaller_1(t *testing.T) {
	webview := engine.New(false)
	loaded := synk.NewTrafficLight()

	// PageLoaded is called when script is executed.
	e := webview.Bind("PageLoaded", loaded.SetGreen)
	require.NoError(t, e)

	// JS caller.
	jsCaller, e := New(webview, 100*time.Millisecond)
	require.NoError(t, e)

	// Run with a simple script that registers a listener.
	webview.SetHtml(`
<!DOCTYPE html>
<html>
	<body>
		<h1>Test</h1>
		<script>
			// Global function.
			function TestMe(a,b,c) {
				return a+b+c;
			};
			PageLoaded();
		</script>
	</body>
</html>
`)
	go webview.Run()

	<-loaded.Green()
	testResult, e := jsCaller.Call[int]("TestMe", 1, 2, 3)

	require.NoError(t, e)
	require.Equal(t, 6, testResult)
}
