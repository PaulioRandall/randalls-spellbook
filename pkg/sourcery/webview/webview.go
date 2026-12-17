package webview

import (
	"fmt"
	"sync"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/trafficlights"
)

// TODO: Needs testing.
// TODO: Add JS Caller
// TODO: Add Init, Eval, and Bind

var (
	mutex  sync.Mutex
	states = trafficlights.NewSignalSet(
		"started",
		"stopped",
		"destroyed",
	)

	optionDebug  = false
	optionTitle  = "Technotelicomnicon"
	optionWidth  = 800
	optionHeight = 600
	optionUrl    = ""

	webview engine.WebView
)

// Reset resets everything, may only be called after the
// webview has been destroyed.
func Reset() {
	mutex.Lock()
	defer mutex.Unlock()

	if states.AnyReds("destroyed") {
		panic("Must shutdown and wait for destroyed before reset")
	}

	optionDebug = false
	optionTitle = "Technotelicomnicon"
	optionWidth = 800
	optionHeight = 600
	optionUrl = ""

	states.SetRed()
}

// Debug enables or disables the debug option. Does nothing
// if the webview is already started.
func Debug(debug bool) {
	mutex.Lock()
	defer mutex.Unlock()

	if webview != nil {
		optionDebug = debug
	}
}

// Size sets the size of the application window.
func Size(width, height int) {
	mutex.Lock()
	defer mutex.Unlock()

	optionWidth, optionHeight = width, height

	if isWebViewActive() {
		webview.SetSize(width, height, engine.HintNone)
	}
}

// Title sets application title.
func Title(title string) {
	mutex.Lock()
	defer mutex.Unlock()

	optionTitle = title

	if isWebViewActive() {
		webview.Dispatch(func() {
			webview.SetTitle(title)
		})
	}
}

// Navigate sets the URL.
func Navigate(url string) {
	mutex.Lock()
	defer mutex.Unlock()

	optionUrl = url

	if isWebViewActive() {
		webview.Navigate(url)
	}
}

// Run starts the webview and exits once clean up is done.
// Call [Shutdown] to terminate.
func Run() error {
	mutex.Lock()
	defer mutex.Unlock()

	if states.AnyGreens() {
		panic("WebView already started, stopped, or destroyed")
	}

	webview = engine.New(optionDebug)
	webview.SetTitle(optionTitle)
	webview.SetSize(optionWidth, optionHeight, engine.HintNone)
	if optionUrl != "" {
		webview.Navigate(optionUrl)
	}

	defer func() {
		states.SetGreen("stopped")
		webview.Destroy()
		webview = nil
		states.SetGreen("destroyed")
	}()

	states.SetGreen("started")
	return runUnlocked()
}

func runUnlocked() (e error) {
	defer func() {
		if r := recover(); r != nil {
			e = fmt.Errorf("%v", r)
		}
	}()

	defer mutex.Lock()
	mutex.Unlock()

	webview.Run()
	return
}

// Shutdown terminates the webview. Clean up is done by the
// process doing the running.
func Shutdown() {
	mutex.Lock()
	defer mutex.Unlock()

	if states.AnyReds("started") {
		panic("Can't terminate when not yet started")
	}

	webview.Terminate()
}

// WaitForStarted suspends execution until the webview has
// started.
func WaitForStarted() {
	states.WaitForGreen("started")
}

// WaitForStopped suspends execution until the webview has
// stopped.
func WaitForStopped() {
	states.WaitForGreen("stopped")
}

// WaitForDestroyed suspends execution until the webview
// has been destroyed.
func WaitForDestroyed() {
	states.WaitForGreen("destroyed")
}

// IsRunning returns true if webview has started but not
// yet stopped.
func IsRunning() bool {
	mutex.Lock()
	defer mutex.Unlock()

	return isWebViewActive()
}

func isWebViewActive() bool {
	started := states.Get("started").IsGreen()
	notStopped := states.Get("stopped").IsRed()
	return started && notStopped
}
