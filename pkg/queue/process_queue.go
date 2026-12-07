package queue

import (
	"sync"
)

type processQueueEntry[T any] struct {
	item T
	next *processQueueEntry[T]
}

// ProcessQueue sequentially and asynchronously processes
// items pushed onto it. Ensure the processor function
// recovers from panics as they are recovered from and
// ignored by the processing goroutine.
//
// Rather than signalling with sync.Cond, a goroutine is
// created when items are pushed on and exits when the
// queue is empty or processing halted. The mutex is not
// locked during processing enabling further pushing and
// other activities.
type ProcessQueue[T any] struct {
	processor  func(T)
	front      *processQueueEntry[T]
	back       *processQueueEntry[T]
	size       int
	mutex      sync.Mutex
	waiter     sync.WaitGroup
	waiterHalt sync.WaitGroup
	running    bool
	halted     bool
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
// the new queue. The old queue will be empty but still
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
			q.front, q.back = entry, entry
		} else {
			q.back.next = entry
			q.back = entry
		}

		q.size++
		q.waiter.Add(1)
	}

	if !q.halted && !q.running {
		q.running = true
		q.waiterHalt.Go(q.run)
	}
}

func (q *ProcessQueue[T]) run() {
	q.mutex.Lock()

	for !q.halted && q.size > 0 {
		item := q.pluck()

		q.mutex.Unlock()
		q.process(item)
		q.mutex.Lock()

		q.waiter.Done()
	}

	q.running = false
	q.mutex.Unlock()
}

func (q *ProcessQueue[T]) pluck() T {
	entry := q.front
	q.size--

	if q.size == 0 {
		q.front, q.back = nil, nil
	} else {
		q.front = entry.next
	}

	return entry.item
}

func (q *ProcessQueue[T]) process(item T) {
	defer recover()
	q.processor(item)
}

// Wait suspends execution until the queue becomes empty.
//
// Execution will resume after the last item has been
// processed, not when that item is taken off the queue.
// This ensures that no new items where pushed on during
// the processsing of the last item. But this will mean
// [ProcessQueue.Empty] and [ProcessQueue.Size] will return
// true and 0 (respectively) for the duration while
// execution remains suspended. New items to be pushed
// during this time will also need to be processed before
// execution resumes.
func (q *ProcessQueue[T]) Wait() {
	q.waiter.Wait()
}

// WaitOnProcessing suspends execution until queue's
// processing goroutine exits.
//
// This will either be because there are no more items in
// queue or processing was explicitly halted. Use
// [ProcessQueue.Wait] if you only want to wait on a
// non-empty queue.
func (q *ProcessQueue[T]) WaitOnProcessing() {
	q.waiterHalt.Wait()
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

	if !q.running && q.size > 0 {
		q.running = true
		q.waiterHalt.Go(q.run)
	}
}

// Clear removes all items from the queue.
func (q *ProcessQueue[T]) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	q.front, q.back = nil, nil
	q.waiter.Add(-q.size)
	q.size = 0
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
