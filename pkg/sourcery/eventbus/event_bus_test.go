package eventbus

import (
	"testing"

	"github.com/stretchr/testify/require"

	//engine "github.com/crgimenes/glaze"
	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"
)

func Test_EventBus_1(t *testing.T) {
	webview := engine.New(true)
	loaded := make(chan struct{})
	result := make(chan struct{})
	testResult := -1

	// PageLoaded is called when script is executed.
	e := webview.Bind("AppPageLoaded", func() {
		close(loaded)
	})
	require.NoError(t, e)

	// ReturnTestResult is called from inside the test event
	// listener.
	e = webview.Bind("AppReturnResult", func(n int) {
		testResult = n
		close(result)
	})
	require.NoError(t, e)

	// Event bus.
	eventBus := New()
	e = eventBus.Setup(webview)
	require.NoError(t, e)

	// Run with a simple script that registers a listener.
	webview.SetHtml(`
<!DOCTYPE html>
<html>
	<body style="background: white;">
		<h1>Test</h1>
		<script>
			AppEventOn("double_number", (n) => AppReturnResult(n*2));
			AppPageLoaded();
		</script>
	</body>
</html>
`)

	go func() {
		defer webview.Terminate()
		<-loaded
		eventBus.Event("double_number", 5)
		<-result

		require.Equal(t, 10, testResult)
	}()

	webview.Run()
}
