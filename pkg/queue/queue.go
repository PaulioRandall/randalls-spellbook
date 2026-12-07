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
	front  *queueEntry[T]
	back   *queueEntry[T]
	size   int
	mutex  sync.Mutex
	waiter sync.WaitGroup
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
			q.front, q.back = entry, entry
		} else {
			q.back.next = entry
			q.back = entry
		}

		q.size++
		q.waiter.Add(1)
	}
}

// Peek returns the item at the front of the queue without
// removing it. False is returned only if the queue was
// empty.
func (q *Queue[T]) Peek() (T, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.front == nil {
		var zero T
		return zero, false
	}

	return q.front.item, true
}

// Pull removes and returns the item at the front of the
// queue. False is returned only if the queue was empty.
func (q *Queue[T]) Pull() (T, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.size == 0 {
		var zero T
		return zero, false
	}

	entry := q.front
	q.size--

	if q.size == 0 {
		q.front, q.back = nil, nil
	} else {
		q.front = entry.next
	}

	q.waiter.Done()
	return entry.item, true
}

// Pluck is the same as [Queue.Pull] except it only returns
// the value, which may be T's zero value if the queue was
// empty. Pluck is provided for easier pulling in single
// value contexts.
func (q *Queue[T]) Pluck() T {
	v, _ := q.Pull()
	return v
}

// Wait suspends execution until the queue becomes empty.
func (q *Queue[T]) Wait() {
	q.waiter.Wait()
}

// Clear removes all items from the queue.
func (q *Queue[T]) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.front, q.back = nil, nil
	q.waiter.Add(-q.size)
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
