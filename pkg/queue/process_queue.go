package queue

import (
	"sync"
)

type processQueueEntry[T any] struct {
	item T
	next *processQueueEntry[T]
}

// ProcessQueue sequentially processes items pushed to it
// using an internal goroutine. Rather than waiting on
// sync.Cond, the goroutine exits when the queue is empty
// and a new one created when more items are added.
type ProcessQueue[T any] struct {
	processor func(T)
	front     *processQueueEntry[T]
	back      *processQueueEntry[T]
	size      int
	mutex     sync.Mutex
	waiter    sync.WaitGroup
	running   bool
	halted    bool
}

// NewProcessQueue initialises with the passed processing
// function.
func NewProcessQueue[T any](processor func(T)) *ProcessQueue[T] {
	if processor == nil {
		panic("Item process function 'processor' must not be nil")
	}

	return &ProcessQueue[T]{
		processor: processor,
	}
}

// UpdateProcessor creates a new process queue with the
// given processor function and moves the contents of q to
// the new queue. The old queue will be empty but is still
// usable.
func UpdateProcessor[T any](q *ProcessQueue[T], processor func(T)) *ProcessQueue[T] {
	if q == nil {
		panic("ProcessQueue 'q' cannot be nil")
	}

	if processor == nil {
		panic("Item process function 'processor' cannot be nil")
	}

	q.mutex.Lock()
	defer q.mutex.Unlock()

	q2 := &ProcessQueue[T]{
		processor: processor,
		front:     q.front,
		back:      q.back,
		size:      q.size,
	}

	q.front = nil
	q.back = nil
	q.size = 0

	return q2
}

// Push adds items to the back of the queue. The items are
// added in the order passed.
func (q *ProcessQueue[T]) Push(items ...T) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for _, item := range items {
		entry := &processQueueEntry[T]{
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

	if !q.halted && !q.running {
		q.running = true
		q.waiter.Go(q.run)
	}
}

func (q *ProcessQueue[T]) run() {
	q.mutex.Lock()

	for v, ok := q.take(); ok; v, ok = q.take() {
		q.mutex.Unlock()
		q.processor(v)
		q.mutex.Lock()

		if q.halted {
			break
		}
	}

	q.running = false
	q.mutex.Unlock()
}

func (q *ProcessQueue[T]) take() (T, bool) {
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

// Wait suspends execution until queue processing stops
// This will either be because there are no more items in
// queue or the processing was explicitly halted.
func (q *ProcessQueue[T]) Wait() {
	q.waiter.Wait()
}

// Halt prevents the processing of queue items until
// [ProcessQueue.Continue] is called.
func (q *ProcessQueue[T]) Halt() {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.halted = true
}

// Halted returns true if processing has been halted.
func (q *ProcessQueue[T]) Halted() bool {
	return q.halted
}

// Continue restarts queue processing after being halted.
func (q *ProcessQueue[T]) Continue() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if !q.halted {
		return
	}

	q.halted = false

	if !q.running && !q.Empty() {
		q.running = true
		q.waiter.Go(q.run)
	}
}

// List returns the queue as a list of items. The queue is
// not modified.
func (q *ProcessQueue[T]) List() []T {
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
func (q *ProcessQueue[T]) Empty() bool {
	return q.size == 0
}

// Size returns the number of items in the queue.
func (q *ProcessQueue[T]) Size() int {
	return q.size
}
