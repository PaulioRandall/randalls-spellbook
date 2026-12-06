package queue

import (
	"sync"
)

type queueEntry[T any] struct {
	item T
	next *queueEntry[T]
}

// Queue is a generic queue data structure implemented
// as a singly linked list with mutex synchronisation.
type Queue[T any] struct {
	front *queueEntry[T]
	back  *queueEntry[T]
	size  int
	mutex sync.Mutex
}

// Push adds items to the back of the queue. The items are
// added in the order passed.
func (q *Queue[T]) Push(items ...T) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for _, item := range items {
		entry := &queueEntry[T]{
			item: item,
			next: nil,
		}

		if q.size == 0 {
			q.front = entry
			q.back = entry
		} else {
			q.back.next = entry
			q.back = entry
		}

		q.size++
	}
}

// Take removes and returns the item at the front of the
// queue. False is returned only if the queue is empty.
func (q *Queue[T]) Take() (T, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.size == 0 {
		var zero T
		return zero, false
	}

	entry := q.front

	if q.size == 1 {
		q.front = nil
		q.back = nil
	} else {
		q.front = entry.next
	}

	q.size--
	return entry.item, true
}

// Clear removes all items from the queue.
func (q *Queue[T]) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.front = nil
	q.back = nil
	q.size = 0
}

// List returns the queue as a list of items. The queue is
// not modified.
func (q *Queue[T]) List() []T {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.size == 0 {
		return nil
	}

	result := make([]T, q.size)

	entry := q.front
	for i := 0; i < q.size; i++ {
		result[i] = entry.item
		entry = entry.next
	}

	return result
}

// Empty returns true if the queue contains no items.
func (q *Queue[T]) Empty() bool {
	return q.size == 0
}

// Size returns the number of items in the queue.
func (q *Queue[T]) Size() int {
	return q.size
}
