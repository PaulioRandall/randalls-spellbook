package queue

import (
	"fmt"
	"strings"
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

func ExampleQueue_wait() {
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
