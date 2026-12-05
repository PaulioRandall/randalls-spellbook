package queue

import (
	"fmt"
	"strings"
)

func Example() {
	// Or MutexQueue
	q := Queue[string]{}

	q.Push("abc")
	q.Push("xyz")

	for !q.Empty() {
		item, _ := q.Take()
		fmt.Println(item)
	}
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

	// Wait until queue has been processed.
	q.Wait()
	// Output:
	// ABC
	// XYZ
}
