package waitex

func Example() {
	// E.g. HTTP server for a desktop app.

	w := New("starting", "started", "finished")

	w.Met("starting")
	go func() {
		w.Met("started")

		// Some process, e.g. HTTP server.

		w.Met("finished")
	}()

	w.WaitForEach("starting", "started")

	// Some process, e.g. WebView.

	w.WaitFor("finished")
}
