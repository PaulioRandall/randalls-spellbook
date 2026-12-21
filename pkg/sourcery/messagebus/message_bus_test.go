package messagebus

import (
	"testing"

	"github.com/stretchr/testify/require"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/synk"
)

func Test_MessageBus_1(t *testing.T) {
	webview := engine.New(false)
	waitForScript := synk.NewTrafficLight()

	messageBus, e := New(webview)
	require.NoError(t, e)

	messageBus.Respond("get_message", func(n ...int) (any, error) {
		result := 0
		for _, v := range n {
			result += v
		}
		return result, nil
	})

	// ReturnResult is for the JS to give back the result
	// of the request.
	testResult := 0
	e = webview.Bind("ReturnResult", func(n int) {
		testResult = n
		waitForScript.SetGreen()
	})
	require.NoError(t, e)

	// Run with a simple script that registers a listener.
	webview.SetHtml(`
<!DOCTYPE html>
<html>
	<body>
		<h1>Test</h1>
		<script>
			AppRequest("get_message", 1, 2, 3)
				.then((r) => ReturnResult(r))
				.catch((e) => ReturnResult(e));
		</script>
	</body>
</html>
`)
	go webview.Run()

	<-waitForScript.Green()

	require.Equal(t, 6, testResult)
}
