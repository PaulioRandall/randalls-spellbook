package sourcery

import (

	// We should be able to swap this for another engine.
	// However, other engines fail to Init js. Perhaps
	// they only allow one Init?
	engine "github.com/PaulioRandall/go-webview"
	_ "github.com/PaulioRandall/go-webview/embedded"
)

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
	SetSize(width, height int, hint AppHint)

	// SetTitle sets the window optionTitle.
	SetTitle(title string)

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

// AppHint used to determine how to interpret provided
// window size.
type AppHint = engine.Hint

const (
	// HintNone interprets provided width and height as
	// the window's default size.
	AppHintNone AppHint = engine.HintNone

	// HintFixed interprets width and height fized, unable
	// to be changed by the end user.
	AppHintFixed = engine.HintFixed

	// HintMin interprets width and height as minimum size
	// of the window.
	AppHintMin = engine.HintMin

	// HintMax interprets width and height as maximum size
	// of the window.
	AppHintMax = engine.HintMax
)

func newWebView(debug bool) appWebView {
	return engine.New(debug)
}
