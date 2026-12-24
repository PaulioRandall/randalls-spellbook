package eventbus

import (
	"log"
	"os"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	//engine "github.com/crgimenes/glaze"
	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"
)

func init() {
	runtime.LockOSThread()
}

var (
	webview    = engine.New(true)
	loaded     = make(chan struct{})
	testResult = -1
	eventBus   = New()
)

func TestMain(m *testing.M) {
	setup()

	code := make(chan int, 1)
	go func() {
		defer webview.Terminate()
		result := m.Run()
		code <- result
	}()

	webview.Run()
	os.Exit(<-code)
}

func setup() {
	// PageLoaded is called when script is executed.
	e := webview.Bind("AppPageLoaded", func() {
		close(loaded)
	})
	if e != nil {
		log.Fatal(e)
	}

	// ReturnTestResult is called from inside the test event
	// listener.
	e = webview.Bind("AppReturnResult", func(n int) {
		testResult = n
	})
	if e != nil {
		log.Fatal(e)
	}

	// Event bus.
	e = eventBus.Setup(webview)
	if e != nil {
		log.Fatal(e)
	}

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
}

func Test_EventBus_1(t *testing.T) {
	<-loaded
	eventBus.EventAwait("double_number", 5)
	require.Equal(t, 10, testResult)
}
