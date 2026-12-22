package sourcery

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"

	"github.com/PaulioRandall/randalls-spellbook/pkg/synk"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/eventbus"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/jscaller"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/messagebus"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/server"
)

// TODO: Needs testing

// appWebView listing Standard Go WebView functions used.
type appWebView interface {
	// Run starts the WebView and returns once terminated.
	Run()

	// Terminate terminates the running webview.
	Terminate()

	// Dispatch runs the passed function on the webview's
	// main thread.
	Dispatch(f func())

	// Destroy cleans up the WebView instance.
	Destroy()

	// SetSize sets the size of the webview.
	SetSize(optionWidth, optionHeight int, optionHint Hint)

	// SetTitle sets the window optionTitle.
	SetTitle(optionTitle string)

	// Navigate opens the specified URL within the WebView.
	Navigate(url string)

	// Init executse the passed JS code on every page load,
	// before window.onload is called.
	Init(js string)

	// Eval executes the passed JS code asynchronously.
	Eval(js string)

	// Bind binds a Go function to the named global JS
	// variable.
	Bind(jsFuncName string, goFunc any) error
}

type Hint = engine.Hint

const (
	HintNone  Hint = engine.HintNone
	HintFixed      = engine.HintFixed
	HintMin        = engine.HintMin
	HintMax        = engine.HintMax
)

var (
	mutex sync.RWMutex

	states = synk.NewTrafficControl(
		"started",
		"stopped",
		"shutdown",
	)

	activeFeatures = synk.NewTrafficControl(
		"webview",
		"webServer",
		"messageBus",
		"eventBus",
		"jsCaller",
	)

	optionWidth  = 800
	optionHeight = 600
	optionHint   = HintNone
	optionTitle  = "Technotelicomnicon"

	webview    appWebView
	webServer  *server.Server
	messageBus *messagebus.MessageBus
	eventBus   *eventbus.EventBus
	jsCaller   *jscaller.JsCaller

	responders = map[string]any{}
	servers    = map[string]http.Handler{}
)

// AppStart calls [AppRun] in a separate goroutine. Any
// returned errors are logged. Use the various wait
// functions to wait on state changes.
func AppStart(debug bool) {
	mutex.Lock()
	defer mutex.Unlock()

	go func() {
		if e := AppRun(debug); e != nil {
			log.Println(e)
		}
	}()
}

// AppRun starts the webview and will exit once clean up is
// done. If started in its own goroutine, use the various
// wait functions to wait on certain activities, and call
// [Shutdown] to terminate.
func AppRun(debug bool) error {
	mutex.Lock()
	defer mutex.Unlock()

	if states.AnyGreens() {
		panic("WebView already started, stopped, or shutdown")
	}

	setup(debug)
	defer tearDown()

	return runUnlocked()
}

func setup(debug bool) {
	var e error

	// --- WebView ---
	webview = engine.New(debug)
	webview.SetSize(optionWidth, optionHeight, optionHint)
	webview.SetTitle(optionTitle)
	optionWidth = 800
	optionHeight = 600
	optionHint = HintNone
	optionTitle = "Technotelicomnicon"
	activeFeatures.SetGreen("webview")

	// --- Server ---
	webServer = server.New()
	for path, handler := range servers {
		webServer.Handler(path, handler)
	}
	webServer.Start()
	host := webServer.WaitForHost()
	webview.Navigate("http://" + host)
	activeFeatures.SetGreen("webServer")

	// --- Message Bus ---
	messageBus, e = messagebus.New(webview)
	if e != nil {
		panic(e)
	}
	for addr, f := range responders {
		messageBus.Respond(addr, f)
	}
	clear(responders)
	activeFeatures.SetGreen("messageBus")

	// --- Event Bus ---
	eventBus, e = eventbus.New(webview)
	if e != nil {
		panic(e)
	}
	activeFeatures.SetGreen("eventBus")

	// --- JS Caller ---
	jsCaller, e = jscaller.New(webview, time.Second)
	if e != nil {
		panic(e)
	}
	activeFeatures.SetGreen("jsCaller")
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

func tearDown() {
	defer states.SetGreen("shutdown")
	defer activeFeatures.SetRed()

	if activeFeatures.AnyGreens("eventBus") {
		eventBus.Shutdown()
		eventBus.WaitForShutdown()
	}

	if activeFeatures.AnyGreens("webServer") {
		e := webServer.Shutdown()
		if e != nil {
			log.Println(e)
		}
		webServer.WaitForShutdown()
	}

	if activeFeatures.AnyGreens("jsCaller") {
		jsCaller.WaitForEmpty()
	}

	if activeFeatures.AnyGreens("webview") {
		webview.Destroy()
		webview = nil
	}
}

// AppShutdown terminates the webview. Clean up is done by
// the goroutine doing the running.
func AppShutdown() {
	mutex.RLock()
	defer mutex.RUnlock()

	if states.AnyReds("started") {
		panic("Can't terminate when not yet started")
	}

	webview.Terminate()
}

// AppEvent dispatches an event to JS listeners on the
// webview.
func AppEvent(eventType string, args ...any) {
	mutex.RLock()
	defer mutex.RUnlock()

	if eventBus == nil {
		panic("Event bus not setup yet")
	}

	eventBus.Event(eventType, args...)
}

// AppJsCall calls a global JavaScript function within the
// webview with the passed arguments. The error must always
// be checked as an error may occur due to timeout, an
// error thrown in the JS, or while parsing the result.
func AppJsCall[T any](funcName string, args ...any) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if jsCaller == nil {
		panic("JS caller not setup yet")
	}

	return jsCaller.Call[T](funcName, args...)
}

// AppRequest sends a request to a registered Go function.
func AppRequest[T any](address string, args ...any) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if messageBus == nil {
		panic("Message bus not setup yet")
	}

	return messageBus.Request[T](address, args...)
}

// AppRespond registers a Go function to an address.
func AppRespond(address string, f any) {
	mutex.RLock()
	defer mutex.RUnlock()

	if messageBus != nil {
		messageBus.Respond(address, f)
		return
	}

	if address == "" {
		panic("Address can't be empty")
	}

	if _, ok := responders[address]; ok {
		panic("Address is already taken: " + address)
	}

	responders[address] = f
}

// AppServerHandler adds a handler to a path on the server.
func AppServerHandler(path string, handler http.Handler) {
	mutex.RLock()
	defer mutex.RUnlock()

	if webServer != nil {
		webServer.Handler(path, handler)
	} else {
		servers[path] = handler
	}
}

// AppServerFunc adds a handler to a path on the server.
func AppServerFunc(path string, handler http.HandlerFunc) {
	mutex.RLock()
	defer mutex.RUnlock()

	if webServer != nil {
		webServer.HandlerFunc(path, handler)
	} else {
		servers[path] = http.HandlerFunc(handler)
	}
}

// AppSize sets the size of the webview window.
func AppSize(width, height int, hint Hint) {
	mutex.RLock()
	defer mutex.RUnlock()

	if webview != nil {
		webview.SetSize(width, height, hint)
	} else {
		optionWidth = width
		optionHeight = height
		optionHint = hint
	}
}

// AppTitle sets the webview window optionTitle.
func AppTitle(title string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if webview != nil {
		webview.Dispatch(func() {
			webview.SetTitle(title)
		})
	} else {
		optionTitle = title
	}
}

// AppWaitForShutdown suspends execution until the webview
// has been destroyed.
func AppWaitForShutdown() {
	states.WaitForGreen("shutdown")
}

// AppWaitForStarted suspends execution until the webview
// has started.
func AppWaitForStarted() {
	states.WaitForGreen("started")
}

// AppWaitForStopped suspends execution until the webview
// has stopped. The webview will continue to clean up and
// destroy itself after the stop signal, but it may take
// some time before the destroyed signal is given.
func AppWaitForStopped() {
	states.WaitForGreen("stopped")
}
