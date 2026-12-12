package sourcery

import (
	"fmt"
	// . "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Example() {
	// Listen for when the app has started.
	AppEventOnce("bob", "app:started", func(ev EventData) {
		fmt.Println("App started")

		go func() {
			// Stop the app after this event is handled.
			defer AppRuntimeStop()

			// Synchronously call the concat message handler.
			if s, e := AppMessage("concat"); e != nil {
				AppError(e)
			} else {
				fmt.Println(s)
			}
		}()
	})

	// Synchronously respond to a message.
	AppMessageOn("concat", func(msg MessageData) (any, error) {
		name, _ := msg.Arg[string](0)
		age, _ := msg.Arg[int](1)
		return fmt.Sprintf("%s (%d)", name, age), nil
	})

	// Launch the app, blocks until exit.
	AppRuntimeStart()

	// Wait for all events to be processed.
	AppEventAwait("")

	// Wait for all errors to be processed.
	AppErrorAwait(nil)
}
