package sourcery

import (
	"fmt"
	// . "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Example() {
	// Listen for when the app has started.
	AppEventOnce("bob", "app:started", func() {
		fmt.Println("App started")

		go func() {
			// Stop the app after this event is handled.
			defer AppRuntimeStop()

			// Synchronously call the 'concat' message handler.
			s, e := AppBackendCall[string]("concat", "Bob", 64)
			if e != nil {
				fmt.Println(s)
			}
		}()
	})

	// Synchronously respond to 'concat' messages.
	AppBackendHandle("concat", func(name string, age int) string {
		return fmt.Sprintf("%s (%d)", name, age)
	})

	// Launch the app, blocks until exit.
	AppRuntimeStart()

	// Wait for all events to be processed.
	AppEventAwait("")

	// Wait for all errors to be processed.
	AppErrorAwait(nil)
}
