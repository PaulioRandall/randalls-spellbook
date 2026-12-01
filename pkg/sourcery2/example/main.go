package example

import (
	"fmt"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

func Example() {
	sourcery.Debug(true)
	sourcery.Title("Example App")
	sourcery.Size(800, 600)

	sourcery.On("main", "sourcery:start", onStart)
	sourcery.On("main", "sourcery:shutdown", onShutdown)
	sourcery.On("main", "sourcery:error", onError)

	// Blocks until exit.
	sourcery.Start()
}

func onError(ev sourcery.Event) {
	err, _ := sourcery.EventArg[error](ev, 0)
	fmt.Println(err)
}

func onStart(_ sourcery.Event) {
	fmt.Println("Application started")
}

func onShutdown(_ sourcery.Event) {
	fmt.Println("Application shut down")
}
