package example

import (
	"fmt"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

func Example() {
	sourcery.Watch()
	sourcery.WindowTitle("Example App")
	sourcery.WindowSize(800, 600)

	sourcery.On("main", "sourcery:start", onStart)
	sourcery.On("main", "sourcery:shutdown", onShutdown)
	sourcery.On("main", "sourcery:error", onError)

	sourcery.Respond("main", func(msg sourcery.Message) (any, error) {
		go sourcery.Liberate()
		return nil, nil
	})

	// Blocks until exit.
	go sourcery.Launch()

	sourcery.Request("main")

	sourcery.LayLow()
}

func onError(ev sourcery.Event) {
	err, _ := ev.Arg[error](0)
	fmt.Println(err)
}

func onStart(_ sourcery.Event) {
	fmt.Println("Application started")
}

func onShutdown(_ sourcery.Event) {
	fmt.Println("Application shut down")
}
