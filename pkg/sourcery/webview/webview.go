package webview

import (
	"fmt"
	"sync"
	"time"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/trafficlights"
)

// TODO: Needs testing.
/*
	TODO: Try plugin system.

	type Plugin interface {
		Setup(WebView) error
		Destroy() error
	}

	Needs new 'created' state so Init, Bind, and Navigate
	can be accessed before started state.

	Convert jsCaller to a Plugin and separate the
	optionTimeout back to its own file.
*/

var (
	mutex  sync.RWMutex
	states = trafficlights.NewSignalSet(
		"started",
		"stopped",
		"destroyed",
	)

	optionDebug   = false
	optionTitle   = "Technotelicomnicon"
	optionWidth   = 800
	optionHeight  = 600
	optionTimeout = time.Second
	optionUrl     = ""

	webview  engine.WebView
	jsCaller *jsFuncCaller
)

// Debug enables or disables the debug option. Does nothing
// if the webview is already started.
func Debug(debug bool) {
	mutex.RLock()
	defer mutex.RUnlock()

	optionDebug = debug
}

// Size sets the size of the application window.
func Size(width, height int) {
	mutex.RLock()
	defer mutex.RUnlock()

	optionWidth, optionHeight = width, height

	if isWebViewActive() {
		webview.SetSize(width, height, engine.HintNone)
	}
}

// Title sets application title.
func Title(title string) {
	mutex.RLock()
	defer mutex.RUnlock()

	optionTitle = title

	if isWebViewActive() {
		webview.Dispatch(func() {
			webview.SetTitle(title)
		})
	}
}

// Timeout sets JS function caller timeout. Does nothing
// if the webview is already started. Defaults to one
// second.
func Timeout(timeout time.Duration) {
	mutex.RLock()
	defer mutex.RUnlock()

	optionTimeout = timeout
}

// Navigate sets the URL.
func Navigate(url string) {
	mutex.RLock()
	defer mutex.RUnlock()

	optionUrl = url

	if isWebViewActive() {
		webview.Navigate(url)
	}
}

// Init sets JS to run before window.onload on every page
// load.
func Init(js string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewActive() {
		panic("Can't Init with JS until webview is running")
	}

	webview.Init(js)
}

// Eval asynchronously evaluates the JS in the webview's
// JS environment. The result is ignored. Use [CallJs] if
// you need a synchronous call for a result.
func Eval(js string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewActive() {
		panic("Can't Eval with JS until webview is running")
	}

	webview.Eval(js)
}

// CallJs calls a global JavaScript function within the
// webview with the passed arguments. The error must always
// be checked as an error may occur due to timeout, an
// error thrown in the JS, or while parsing the result.
func CallJs[T any](funcName string, args ...any) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewActive() {
		panic("Can't call JS function until webview is running")
	}

	return jsCaller.Call[T](funcName, args...)
}

// Bind binds a Go function to the webview's global JS
// environment. It is bound on every page load before
// window.onload.
func Bind(jsName string, goFunc any) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewActive() {
		panic("Can't Bind Go func until webview is running")
	}

	if e := webview.Bind(jsName, goFunc); e != nil {
		e = fmt.Errorf("Unable to bind Go func '%s': %w", jsName, e)
		panic(e)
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
		webview.Destroy()
		webview = nil
		states.SetGreen("destroyed")
	}()

	var e error
	jsCaller, e = newJsFuncCaller(webview, optionTimeout)
	if e != nil {
		return e
	}

	return runUnlocked()
}

func runUnlocked() (e error) {
	defer func() {
		if r := recover(); r != nil {
			e = fmt.Errorf("%v", r)
		}
	}()

	defer states.SetGreen("stopped")
	defer mutex.Lock()

	states.SetGreen("started")
	mutex.Unlock()

	webview.Run()
	return
}

// Shutdown terminates the webview. Clean up is done by the
// process doing the running.
func Shutdown() {
	mutex.RLock()
	defer mutex.RUnlock()

	if states.AnyReds("started") {
		panic("Can't terminate when not yet started")
	}

	webview.Terminate()
}

// IsRunning returns true if webview has started but not
// yet stopped.
func IsRunning() bool {
	mutex.RLock()
	defer mutex.RUnlock()

	return isWebViewActive()
}

func isWebViewActive() bool {
	started := states.Get("started").IsGreen()
	notStopped := states.Get("stopped").IsRed()
	return started && notStopped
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
