package webview

import (
	"fmt"
	"log"
	"sync"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/trafficlights"
)

// TODO: Needs testing.

var (
	mutex   sync.RWMutex
	webview engine.WebView
	states  = trafficlights.NewSignalSet(
		"created",
		"started",
		"stopped",
		"shutdown",
	)
)

// Start calls [Run] in its own goroutine. Errors are
// logged. Use the various wait functions to wait on
// certain activities, and call [Shutdown] to terminate.
func Start(debug bool) {
	go func() {
		if e := Run(debug); e != nil {
			log.Println(e)
		}
	}()
}

// Run starts the webview and will exit once clean up is
// done. If started in its own goroutine, use the various
// wait functions to wait on certain activities, and call
// [Shutdown] to terminate.
func Run(debug bool) error {
	mutex.Lock()
	defer mutex.Unlock()

	if states.AnyGreens() {
		panic("WebView already started, stopped, or shutdown")
	}

	webview := engine.New(debug)
	states.SetGreen("created")

	defer func() {
		shutdownFeatures()
		webview.Destroy()
		webview = nil
		states.SetGreen("shutdown")
	}()

	setupFeatures()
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
// goroutine doing the running.
func Shutdown() {
	mutex.RLock()
	defer mutex.RUnlock()

	if states.AnyReds("started") {
		panic("Can't terminate when not yet started")
	}

	webview.Terminate()
}

// HasStarted returns true if webview has started but not
// yet stopped.
func HasStarted() bool {
	mutex.RLock()
	defer mutex.RUnlock()

	return isWebViewActive()
}

func isWebViewCreated() bool {
	createdOrStarted := states.AnyGreens("created", "started")
	notStopped := states.AnyReds("stopped")
	return createdOrStarted && notStopped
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
// stopped. The webview will continue to clean up and
// destroy itself after the stop signal, but it may take
// some time before the destroyed signal is given.
func WaitForStopped() {
	states.WaitForGreen("stopped")
}

// WaitForShutdown suspends execution until the webview
// has been destroyed.
func WaitForShutdown() {
	states.WaitForGreen("shutdown")
}
