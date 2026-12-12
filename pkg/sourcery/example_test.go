package sourcery

import (
	"fmt"
	// . "github.com/PaulioRandall/randalls-spellbook/pkg/sourcery"
)

func Example() {
	AppEventOnce("bob", "app:started", func(ev EventData) {
		fmt.Println("App started")

		go func() {
			defer AppRuntimeExit()

			if s, e := AppMessage("concat"); e != nil {
				AppError(e)
			} else {
				fmt.Println(s)
			}
		}()
	})

	AppMessageResponse("concat", func(msg MessageData) (any, error) {
		name, _ := msg.Arg[string](0)
		age, _ := msg.Arg[int](1)
		return fmt.Sprintf("%s (%d)", name, age), nil
	})

	AppRuntimeLaunch()
}
