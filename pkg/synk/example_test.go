package synk

import (
	"fmt"
	"time"
)

func ExampleTrafficLight() {
	processed := NewTrafficLight()
	done := NewTrafficLight()

	go func() {
		time.Sleep(10 * time.Millisecond)
		processed.SetGreen()
	}()

	go func() {
		for processed.IsRed() {
			time.Sleep(time.Millisecond)
		}

		done.SetGreen()
	}()

	done.WaitForGreen()
}

func ExampleTrafficLight_usingChannels() {
	// This is the channel and flag version of the
	// TrafficLight example. It's to demonstrate that
	// TrafficLight is typically only useful when used with
	// a TrafficControl, to clarify verbose code, or when you
	// need to pass the signal and its flag around.

	// - processed := NewTrafficLight()
	// - done := NewTrafficLight()
	doneFlag := false
	done := make(chan bool)

	go func() {
		time.Sleep(10 * time.Millisecond)

		// - processed.SetGreen()
		doneFlag = true
	}()

	go func() {
		// - for processed.IsRed() {
		for !doneFlag {
			time.Sleep(time.Millisecond)
		}

		// - done.SetGreen()
		close(done)
	}()

	// - done.WaitForGreen()
	<-done
}

func ExampleTrafficControl() {
	// E.g. HTTP server for a desktop app.

	ss := NewTrafficControl(
		"server-starting",
		"server-started",
		"server-finished",
	)

	ss.SetGreen("server-starting")
	go func() {
		ss.SetGreen("server-started")
		// Some process, e.g. run HTTP server.
		ss.SetGreen("server-finished")
	}()

	ss.Create("side-hustle")
	go func() {
		// Do quick thing.
		ss.SetGreen("side-hustle")
	}()

	ss.WaitForGreen("server-starting", "server-started")

	// Some process, e.g. run WebView.

	// Wait for every light to become green at least once.
	ss.WaitForGreen()
}

func ExampleTrafficControl_addAndDrop() {
	ss := NewTrafficControl()

	ss.Create("A", "B")
	go ss.Delete("A", "B")

	ss.WaitForGreen("A", "B")
}

func ExampleTrafficControl_names() {
	ss := NewTrafficControl("A", "B", "C", "D")

	ss.SetGreen("A")
	ss.Delete("B")

	// Use TrafficControl.Names() unless they must be sorted.
	fmt.Println(ss.NameGreens(ss.NamesSorted()...))
	fmt.Println(ss.NameReds(ss.NamesSorted()...))
	// Output:
	// [A]
	// [C D]
}

func ExampleTrafficControl_WaitForGreen() {
	ss := NewTrafficControl("A", "B", "C")

	go func() {
		ss.SetGreen("A", "B")
		ss.SetRed("A") // Reset
		ss.Create("D") // Not evaluated on first loop iteration
		ss.Delete("C")
		// A and D are red but the ss.WaitForGreen will exit
	}()

	go func() {
		time.Sleep(10 * time.Millisecond)
		ss.SetGreen("D")
		ss.SetRed("B", "D") // Reset
		ss.SetGreen("A")
		// B and D are red but the ss.WaitForGreen will exit
	}()

	go func() {
		time.Sleep(20 * time.Millisecond)

		// Just set all red lights to green so we can go home.
		ss.SetGreen(ss.NameReds()...)
	}()

	// Strictly waits for all lights to become green, i.e.
	// if a new signal head is created or one gets reset to
	// red then the loop iterates. This loop will likely
	// iterate 3 times (a race condition is possible but
	// very unlikely).
	//
	// If we didn't have the loop then conditions A and D
	// would likely never have been green at least once by
	// the end of the example.
	for ss.WaitForGreen() {
	}
}
