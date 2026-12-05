package queue

import (
	"sync"
)

// ProcessQueue sequentially processes items pushed to it
// using an internal goroutine. Rather than waiting on
// sync.Cond, the goroutine exits when the queue is empty
// and a new one created when more items are added.
type ProcessQueue[T any] struct {
	que     Queue[T]
	process func(T)
	mutex   sync.Mutex
	waiter  sync.WaitGroup
	running bool
	halted  bool
}

// NewProcessQueue initialises with the passed processing
// function.
func NewProcessQueue[T any](process func(T)) *ProcessQueue[T] {
	if process == nil {
		panic("Item process function 'process' must not be nil")
	}

	return &ProcessQueue[T]{
		process: process,
	}
}

// Push adds items to the back of the queue. The items are
// added in the order passed.
func (pq *ProcessQueue[T]) Push(items ...T) {
	pq.mutex.Lock()
	defer pq.mutex.Unlock()

	pq.que.Push(items...)

	if !pq.halted && !pq.running {
		pq.running = true
		pq.waiter.Go(pq.run)
	}
}

func (pq *ProcessQueue[T]) run() {
	pq.mutex.Lock()

	for v, ok := pq.que.Take(); ok; v, ok = pq.que.Take() {
		pq.mutex.Unlock()
		pq.process(v)
		pq.mutex.Lock()

		if pq.halted {
			break
		}
	}

	pq.running = false
	pq.mutex.Unlock()
}

// Wait suspends execution until queue processing stops
// This will either be because there are no more items in
// queue or the processing was explicitly halted.
func (pq *ProcessQueue[T]) Wait() {
	pq.waiter.Wait()
}

// Halt prevents the processing of queue items until
// [ProcessQueue.Continue] is called.
func (pq *ProcessQueue[T]) Halt() {
	pq.mutex.Lock()
	defer pq.mutex.Unlock()
	pq.halted = true
}

// Halted returns true if processing has been halted.
func (pq *ProcessQueue[T]) Halted() bool {
	return pq.halted
}

// Continue restarts queue processing after being halted.
func (pq *ProcessQueue[T]) Continue() {
	pq.mutex.Lock()
	defer pq.mutex.Unlock()

	if !pq.halted {
		return
	}

	pq.halted = false

	if !pq.running && !pq.que.Empty() {
		pq.running = true
		pq.waiter.Go(pq.run)
	}
}

// Empty returns true if the queue contains no items.
func (pq *ProcessQueue[T]) Empty() bool {
	return pq.que.Empty()
}

// Size returns the number of items in the queue.
func (pq *ProcessQueue[T]) Size() int {
	return pq.que.Size()
}
