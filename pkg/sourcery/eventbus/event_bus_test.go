package eventbus

import (
	"testing"

	"github.com/stretchr/testify/require"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/synk"
)

func Test_EventBus_1(t *testing.T) {
	webview := engine.New(false)
	loaded := synk.NewTrafficLight()
	result := synk.NewTrafficLight()

	// PageLoaded is called when script is executed.
	e := webview.Bind("PageLoaded", loaded.SetGreen)
	require.NoError(t, e)

	// ReturnTestResult is called from inside the test event
	// listener.
	testResult := -1
	e = webview.Bind("ReturnResult", func(n int) {
		testResult = n
		result.SetGreen()
	})
	require.NoError(t, e)

	// Event bus.
	eventBus, e := New(webview)
	require.NoError(t, e)

	// Run with a simple script that registers a listener.
	webview.SetHtml(`
<!DOCTYPE html>
<html>
	<body>
		<h1>Test</h1>
		<script>
			AppEventOn("double_number", (n) => ReturnResult(n*2));
			PageLoaded();
		</script>
	</body>
</html>
`)
	go webview.Run()

	<-loaded.Green()
	eventBus.Event("double_number", 5)
	<-result.Green()

	require.Equal(t, 10, testResult)
}
