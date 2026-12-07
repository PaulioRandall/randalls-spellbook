package queue

import (
	"fmt"
	"strings"
	"sync"
)

func Example() {
	q := Queue[string]{}

	q.Push("abc")
	q.Push("xyz")

	for !q.Empty() {
		item, _ := q.Pull()
		fmt.Println(item)
	}
	// Output:
	// abc
	// xyz
}

func ExampleQueue_Wait() {
	q := Queue[string]{}

	q.Push("abc")
	q.Push("xyz")

	go func() {
		for !q.Empty() {
			item, _ := q.Pull()
			fmt.Println(item)
		}
	}()

	// Wait until the queue is empty.
	q.Wait()
	// Output:
	// abc
	// xyz
}

func ExampleProcessQueue() {
	q := NewProcessQueue[string](func(s string) {
		s = strings.ToUpper(s)
		fmt.Println(s)
	})

	q.Push("abc")
	q.Push("xyz")

	// Wait until the queue is empty.
	q.Wait()
	// Output:
	// ABC
	// XYZ
}

func ExampleProcessQueue_Await() {
	q := NewProcessQueue[string](func(s string) {
		// Meh
	})

	go q.Push("X", "Y", "Z")

	// Will wait for items "A", "B", and "C" to be processed
	// but not "X", "Y", or "Z".
	q.Await("A", "B", "C")
}

func ExampleProcessQueue_Awaitable() {
	q1 := NewProcessQueue[string](func(s string) {
		// Meh
	})

	q2 := NewProcessQueue[int](func(n int) {
		// Meh
	})

	var awaiter sync.WaitGroup

	q1.Awaitable(&awaiter, "A", "B", "C")
	q2.Awaitable(&awaiter, 1, 2, 3)
	q1.Push("X", "Y", "Z")

	// Will wait for items "A", "B", "C", 1, 2, and 3 to be
	// processed but not "X", "Y", or "Z".
	awaiter.Wait()
}

func ExampleBlockingQueue() {
	q := NewBlockingQueue[string]()

	go func() {
		// When q.Unblock is called q.Pull will return even if
		// there are no items in queue. When the queue finally
		// becomes empty it will return false which terminates
		// the loop.
		for item, ok := q.Pull(); ok; item, ok = q.Pull() {
			fmt.Println(item)
		}
	}()

	q.Push("abc")
	q.Push("xyz")

	q.Unblock()

	// Wait until the queue is empty.
	q.Wait()
	// Output:
	// abc
	// xyz
}
