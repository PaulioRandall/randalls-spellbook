package sourcery

// WithDebug enables or disables debugging.
func WithDebug(enable bool) {
	globalApp.debug = enable
}

// WithTitle sets application title.
func WithTitle(title string) {
	globalApp.title = title
}

// WithSize sets the initial size of the application
// window.
func WithSize(width, height int) {
	globalApp.width = width
	globalApp.height = height
}
