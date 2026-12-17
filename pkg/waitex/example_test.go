package waitex

import (
	"fmt"
	"time"
)

func Example() {
	// E.g. HTTP server for a desktop app.

	w := New(
		"server-starting",
		"server-started",
		"server-finished",
	)

	w.Met("server-starting")
	go func() {
		w.Met("server-started")

		// Some process, e.g. run HTTP server.

		w.Met("server-finished")
	}()

	w.Add("side-hustle")
	go func() {
		// Do quick thing.

		w.Met("side-hustle")
	}()

	w.WaitFor("server-starting", "server-started")

	// Some process, e.g. run WebView.

	w.WaitFor(w.Names()...) // Wait for every condition
}

func Example_addAndDrop() {
	w := New()

	w.Add("A", "B")
	go w.Delete("A", "B")

	w.WaitFor("A", "B")
}

func Example_names() {
	w := New("A", "B", "C", "D")

	w.Met("A")
	w.Delete("B")

	fmt.Println(w.NameMet(w.Names()...))
	fmt.Println(w.NameUnmet(w.Names()...))
	// Output:
	// [A]
	// [C D]
}

func Example_strictWaitFor() {
	w := New("A", "B", "C")

	go func() {
		w.Met("A")
		w.Unmet("A") // Reset
		w.Met("B")
		w.Add("D") // Not evaluated on first loop iteration
		w.Delete("C")
		// A and D are unmet but the w.WaitFor will exit
	}()

	go func() {
		time.Sleep(10 * time.Millisecond)
		w.Unmet("B") // Reset
		w.Met("D")
		w.Unmet("D") // Reset
		w.Met("A")
		// B and D are unmet but the w.WaitFor will exit
	}()

	go func() {
		time.Sleep(20 * time.Millisecond)

		// Just meet all unmet conditions so we can go home.
		w.Met(w.NameUnmet()...)
	}()

	// Strictly waits for all, i.e. if a new condition is
	// added or one gets reset as unmet then the loop
	// iterates. This loop will likely iterate 3 times (a
	// race condition is possible but unlikely).
	//
	// If we didn't have the loop then conditions A and D
	// would likely be unmet by the end of the example.
	for w.AnyUnmet() {
		w.WaitFor(w.Names()...)
	}
}
