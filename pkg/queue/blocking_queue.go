package queue

import (
	"sync"
)

type blockingQueueEntry[T any] struct {
	item T
	next *blockingQueueEntry[T]
}

// BlockingQueue blocks when calling [BlockingQueue.Pull].
// The [BlockingQueue.Unblock] and [BlockingQueue.Block]
// can be used to disable and reenable blocking.
type BlockingQueue[T any] struct {
	front     *blockingQueueEntry[T]
	back      *blockingQueueEntry[T]
	size      int
	unblocked bool
	mutex     sync.Mutex
	cond      *sync.Cond
	waiter    sync.WaitGroup
}

// NewBlockingQueue returns a new queue with blocking
// enabled by default.
func NewBlockingQueue[T any]() *BlockingQueue[T] {
	q := &BlockingQueue[T]{}
	q.cond = sync.NewCond(&q.mutex)
	return q
}

// Push adds items to the back of the queue. The items are
// added in the order passed.
func (q *BlockingQueue[T]) Push(items ...T) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for _, item := range items {
		entry := &blockingQueueEntry[T]{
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
		q.cond.Signal()
	}
}

// Peek returns the item at the front of the queue without
// removing it. False is returned only if the queue was
// empty.
func (q *BlockingQueue[T]) Peek() (T, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if q.front == nil {
		var zero T
		return zero, false
	}

	return q.front.item, true
}

// Pull removes and returns the item at the front of the
// queue. Execution is suspended until an item is queued
// to be taken unless the queue is unblocked.
func (q *BlockingQueue[T]) Pull() (T, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for !q.unblocked && q.size == 0 {
		q.cond.Wait()
	}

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

// Pluck is the same as [BlockingQueue.Pull] except it only
// returns the value, which may be T's zero value if the
// queue was empty. Pluck is provided for easier pulling in
// single value contexts.
func (q *BlockingQueue[T]) Pluck() T {
	v, _ := q.Pull()
	return v
}

// Wait suspends execution until the queue becomes empty.
func (q *BlockingQueue[T]) Wait() {
	q.waiter.Wait()
}

// Unblock turns off blocking. Executions suspended within
// [BlockingQueue.Pull] will be woken up and return false.
func (q *BlockingQueue[T]) Unblock() {
	q.unblocked = true
	q.cond.Broadcast()
}

// Block turns blocking back on.
func (q *BlockingQueue[T]) Block() {
	q.unblocked = false
}

// Clear removes all items from the queue.
func (q *BlockingQueue[T]) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.front, q.back = nil, nil
	q.waiter.Add(-q.size)
	q.size = 0
}

// List returns the queue as a list of items. The queue is
// not modified.
func (q *BlockingQueue[T]) List() []T {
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
func (q *BlockingQueue[T]) Empty() bool {
	return q.size == 0
}

// Size returns the number of items in the queue.
func (q *BlockingQueue[T]) Size() int {
	return q.size
}
