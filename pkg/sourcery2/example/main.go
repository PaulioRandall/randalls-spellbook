package example

import (
	"fmt"

	"github.com/PaulioRandall/randalls-spellbook/pkg/sourcery2"
)

func Example() {
	sourcery.WithDebug(true)
	sourcery.WithTitle("Example App")
	sourcery.WithSize(800, 600)

	sourcery.On("main", "sourcery:start", onStart)
	sourcery.On("main", "sourcery:exit", onExit)
	sourcery.On("main", "sourcery:error", onError)

	sourcery.Run()
}

func onError(ev sourcery.Event) {
	err, _ := sourcery.EventArg[error](ev, 0)
	fmt.Println(err)
}

func onStart(_ sourcery.Event) {
	fmt.Println("Application started")
}

func onExit(_ sourcery.Event) {
	fmt.Println("Application exiting")
}
