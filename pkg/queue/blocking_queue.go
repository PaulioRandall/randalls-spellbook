package queue

import (
	"sync"
)

type blockingQueueEntry[T any] struct {
	item T
	next *blockingQueueEntry[T]
}

// BlockingQueue blocks when calling [BlockingQueue.Take].
// The [BlockingQueue.Unblock] and [BlockingQueue.Block]
// can be used to disable and reenable blocking.
type BlockingQueue[T any] struct {
	front     *blockingQueueEntry[T]
	back      *blockingQueueEntry[T]
	size      int
	mutex     sync.Mutex
	cond      *sync.Cond
	unblocked bool
}

// NewBlockingQueue returns a new empty blocking queue.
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
			q.front = entry
			q.back = entry
		} else {
			q.back.next = entry
			q.back = entry
		}

		q.size++
		q.cond.Signal()
	}
}

// Take removes and returns the item at the front of the
// queue. Execution is suspended until an item is queued
// to be taken.
func (q *BlockingQueue[T]) Take() (T, bool) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for q.size == 0 {
		if q.unblocked {
			var zero T
			return zero, false
		}

		q.cond.Wait()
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

// Unblock turns off blocking. Executions suspended within
// [BlockingQueue.Take] will be woken up and return false.
func (q *BlockingQueue[T]) Unblock() {
	q.unblocked = true
	q.cond.Broadcast()
}

// Block turns on blocking.
func (q *BlockingQueue[T]) Block() {
	q.unblocked = false
}

// Clear removes all items from the queue.
func (q *BlockingQueue[T]) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.front = nil
	q.back = nil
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
