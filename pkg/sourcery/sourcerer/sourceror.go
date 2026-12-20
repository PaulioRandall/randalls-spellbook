package sourcerer

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/PaulioRandall/randalls-spellbook/pkg/synk"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/sourcerer/eventbus"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/sourcerer/jscaller"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/sourcerer/messagebus"
	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery/sourcerer/server"
)

// Standard Go WebView except hint must be a string.
type WebView interface {
	// Run starts the WebView and returns once terminated.
	Run()

	// Terminate terminates the running webview.
	Terminate()

	// Navigate opens the specified URL within the WebView.
	Navigate(url string)

	// Init executes the passed JS code before window.onload
	// on every page load.
	Init(js string)

	// Eval executes the passed JS code asynchronously.
	Eval(js string)

	// Bind binds a Go function to the named global JS
	// variable.
	Bind(jsFuncName string, goFunc any) error
}

// Sourcerer is an adapter over the standard webview.
type Sourcerer struct {
	mutex   sync.RWMutex
	webview WebView
	states  *synk.TrafficControl

	webServer  *server.Server
	messageBus *messagebus.MessageBus
	eventBus   *eventbus.EventBus
	jsCaller   *jscaller.JsCaller
}

// New creates a new Sourceror for the given WebView.
func New(webview WebView) *Sourcerer {
	var e error

	if webview == nil {
		panic("WebView must not be nil")
	}

	messageBus, e := messagebus.New(webview)
	if e != nil {
		panic(e)
	}

	eventBus, e := eventbus.New(webview)
	if e != nil {
		panic(e)
	}

	jsCaller, e := jscaller.New(webview, time.Second)
	if e != nil {
		panic(e)
	}

	return &Sourcerer{
		webview:    webview,
		webServer:  server.New(),
		messageBus: messageBus,
		eventBus:   eventBus,
		jsCaller:   jsCaller,
		states: synk.NewTrafficControl(
			"started",
			"stopped",
			"shutdown",
		),
	}
}

// Run starts the webview and will exit once clean up is
// done. If started in its own goroutine, use the various
// wait functions to wait on certain activities, and call
// [Shutdown] to terminate.
func (s *Sourcerer) Run() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.states.AnyGreens() {
		panic("WebView already started, stopped, or shutdown")
	}

	s.webServer.Start()
	host := s.webServer.WaitForHost()
	s.webview.Navigate("http://" + host)

	defer s.states.SetGreen("shutdown")
	return s.runUnlocked()
}

func (s *Sourcerer) runUnlocked() (e error) {
	defer func() {
		if r := recover(); r != nil {
			e = fmt.Errorf("%v", r)
		}
	}()

	defer s.states.SetGreen("stopped")
	defer s.mutex.Lock()

	s.states.SetGreen("started")
	s.mutex.Unlock()

	s.webview.Run()
	return
}

// Shutdown terminates the webview. Clean up is done by the
// goroutine doing the running.
func (s *Sourcerer) Shutdown() {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if s.states.AnyReds("started") {
		panic("Can't terminate when not yet started")
	}

	s.webview.Terminate()
}

// JsCall calls a global JavaScript function within the
// webview with the passed arguments. The error must always
// be checked as an error may occur due to timeout, an
// error thrown in the JS, or while parsing the result.
func (s *Sourcerer) JsCall[T any](funcName string, args ...any) (T, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if !s.isWebViewActive() {
		panic("Can't call JS function until webview is running")
	}

	return s.jsCaller.Call[T](funcName, args...)
}

// ServerHandler adds a handler to a path on the server.
func (s *Sourcerer) ServerHandler(path string, handler http.Handler) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	s.webServer.Handler(path, handler)
}

// ServerFunc adds a handler to a path on the server.
func (s *Sourcerer) ServerFunc(path string, handler http.HandlerFunc) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	s.webServer.HandlerFunc(path, handler)
}

// ServerHost returns the server URL (schemeless).
func (s *Sourcerer) ServerHost() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	return s.webServer.Host()
}

// Event dispatches an event to the frontend.
func (s *Sourcerer) Event(eventType string, args ...any) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	s.eventBus.Event(eventType, args...)
}

// Request sends a request to specified backend address.
func (s *Sourcerer) Request[T any](address string, args ...any) (T, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.messageBus.Request[T](address, args...)
}

// Recieve sends a request to specified backend address.
func (s *Sourcerer) Recieve(address string, f any) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	s.messageBus.Recieve(address, f)
}

// WaitForStarted suspends execution until the webview has
// started.
func (s *Sourcerer) WaitForStarted() {
	s.states.WaitForGreen("started")
}

// WaitForStopped suspends execution until the webview has
// stopped. The webview will continue to clean up and
// destroy itself after the stop signal, but it may take
// some time before the destroyed signal is given.
func (s *Sourcerer) WaitForStopped() {
	s.states.WaitForGreen("stopped")
}

// WaitForShutdown suspends execution until the webview
// has been destroyed.
func (s *Sourcerer) WaitForShutdown() {
	s.states.WaitForGreen("shutdown")
}

func (s *Sourcerer) isWebViewActive() bool {
	started := s.states.Get("started").IsGreen()
	notStopped := s.states.Get("stopped").IsRed()
	return started && notStopped
}
