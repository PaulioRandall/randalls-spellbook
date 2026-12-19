package webview

import (
	"fmt"
	"log"
	"net/http"
	"time"

	engine "github.com/PaulioRandall/go-webview"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/webview/eventbus"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/webview/jscaller"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/webview/messagebus"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/webview/server"
)

var (
	optionHint   = engine.HintNone
	optionTitle  = "Technotelicomnicon"
	optionWidth  = 800
	optionHeight = 600
	optionUrl    = ""

	webServer     = server.New()
	messageBus    *messagebus.MessageBus
	eventBus      *eventbus.EventBus
	jsCallTimeout time.Duration = time.Second
	jsCaller      *jscaller.JsCaller
)

func setupFeatures() {
	var e error
	setupOptions()

	go func() {
		if e := webServer.Run(); e != nil {
			log.Println(e)
		}
	}()

	jsCaller, e = jscaller.New(webview, jsCallTimeout)
	if e != nil {
		log.Println(e)
	}

	messageBus, e = messagebus.New(webview)
	if e != nil {
		log.Println(e)
	}

	eventBus, e = eventbus.New(webview)
	if e != nil {
		log.Println(e)
	}

	if optionUrl != "" {
		webview.Navigate(optionUrl)
	} else if host := webServer.WaitForHost(); host != "" {
		webview.Navigate(host)
	}
}

func shutdownFeatures() {
	webServer.Shutdown()
	destroyOptions()

	jsCaller.WaitForEmpty()
	webServer.WaitForShutdown()
}

func setupOptions() {
	webview.SetTitle(optionTitle)
	webview.SetSize(optionWidth, optionHeight, optionHint)
}

func destroyOptions() {
	optionHint = engine.HintNone
	optionTitle = "Technotelicomnicon"
	optionWidth = 800
	optionHeight = 600
	optionUrl = ""
}

// WindowSize sets the size of the application window.
func WindowSize(width, height int) {
	mutex.RLock()
	defer mutex.RUnlock()

	if isWebViewActive() {
		webview.SetSize(width, height, optionHint)
	} else {
		optionWidth, optionHeight = width, height
	}
}

// WindowTitle sets application title.
func WindowTitle(title string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if isWebViewActive() {
		webview.Dispatch(func() {
			webview.SetTitle(title)
		})
	} else {
		optionTitle = title
	}
}

// Navigate navigates to the URL. Defaults to an emtpy
// string. If an empty string is set on start then the
// webview will navigate to the server.
func Navigate(url string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if isWebViewActive() {
		webview.Navigate(url)
	} else {
		optionUrl = url
	}
}

// JsInit sets JS to run before window.onload on every page
// load.
func JsInit(js string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewCreated() {
		panic("Can't Init with JS until webview is created")
	}

	webview.Init(js)
}

// JsEval asynchronously evaluates the JS in the webview's
// JS environment. The result is ignored. Use [CallJs] if
// you need a synchronous call for a result.
func JsEval(js string) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewCreated() {
		panic("Can't Eval with JS until webview is created")
	}

	webview.Eval(js)
}

// Bind binds a Go function as a global function in
// the webview's. It is initialised on every page load
// before window.onload.
func Bind(jsFuncName string, goFunc any) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewCreated() {
		panic("Can't Bind Go func until webview is created")
	}

	if e := webview.Bind(jsFuncName, goFunc); e != nil {
		e = fmt.Errorf("Unable to bind Go func '%s': %w", jsFuncName, e)
		panic(e)
	}
}

// JsCallTimeout sets JS function caller timeout. Does
// nothing if the webview is already started. Defaults to
// one second.
func JsCallTimeout(timeout time.Duration) {
	mutex.RLock()
	defer mutex.RUnlock()

	if isWebViewCreated() {
		panic("Can't change JS caller timout after webview has started")
	}

	jsCallTimeout = timeout
}

// JsCall calls a global JavaScript function within the
// webview with the passed arguments. The error must always
// be checked as an error may occur due to timeout, an
// error thrown in the JS, or while parsing the result.
func JsCall[T any](funcName string, args ...any) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()

	if !isWebViewActive() {
		panic("Can't call JS function until webview is running")
	}

	return jsCaller.Call[T](funcName, args...)
}

// ServerHandler adds a handler to a path on the server.
func ServerHandler(path string, handler http.Handler) {
	mutex.RLock()
	defer mutex.RUnlock()

	webServer.Handler(path, handler)
}

// ServerFunc adds a handler to a path on the server.
func ServerFunc(path string, handler http.HandlerFunc) {
	mutex.RLock()
	defer mutex.RUnlock()

	webServer.HandlerFunc(path, handler)
}

// ServerHost returns the server URL (schemeless).
func ServerHost() string {
	mutex.RLock()
	defer mutex.RUnlock()

	return webServer.Host()
}

// Event dispatches an event to the frontend.
func Event(eventType string, args ...any) {
	mutex.RLock()
	defer mutex.RUnlock()
	eventBus.Event(eventType, args...)
}

// Request sends a request to specified backend address.
func Request[T any](address string, args ...any) (T, error) {
	mutex.RLock()
	defer mutex.RUnlock()
	return messageBus.Request[T](address, args...)
}

// Recieve sends a request to specified backend address.
func Recieve(address string, f any) {
	mutex.RLock()
	defer mutex.RUnlock()
	messageBus.Recieve(address, f)
}
