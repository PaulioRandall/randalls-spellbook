package queue

import (
	"sync"
)

type processQueueEntry[T any] struct {
	item    T
	next    *processQueueEntry[T]
	awaiter *sync.WaitGroup
}

// ProcessQueue sequentially and asynchronously processes
// items pushed onto it. Ensure the passed processor
// function recovers from panics as the queue will silently
// recover and ignore the result.
//
// Rather than signalling with sync.Cond, a goroutine is
// created when items are pushed on and exits when the
// queue is empty or processing halted. The mutex is not
// locked during processing enabling further pushing and
// other activities.
type ProcessQueue[T any] struct {
	processor func(T)
	front     *processQueueEntry[T]
	back      *processQueueEntry[T]
	size      int
	mutex     sync.Mutex
	waiter    sync.WaitGroup
	waiterGo  sync.WaitGroup
	running   bool
	halted    bool
}

// NewProcessQueue initialises with the passed processing
// function. Panic ensues if processor is nil.
func NewProcessQueue[T any](processor func(T)) *ProcessQueue[T] {
	if processor == nil {
		panic("Item process function 'processor' must not be nil")
	}

	return &ProcessQueue[T]{
		processor: processor,
	}
}

// SetProcessor sets the function that processes queue
// items. Panic ensues if processor is nil.
func (q *ProcessQueue[T]) SetProcessor(processor func(T)) {
	if processor == nil {
		panic("Item process function 'processor' must not be nil")
	}

	q.mutex.Lock()
	q.processor = processor
	q.mutex.Unlock()
}

// Push adds items to the back of the queue. The items are
// added in the order passed.
func (q *ProcessQueue[T]) Push(items ...T) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.push(items, nil)
}

// Await adds items to the back of the queue then execution
// is suspended until all those items have been processed.
//
// Execution will resume after the last item has been
// processed so the queue can be used for prerequsite
// processing without the user needing to import sync
// package and manually manage wait groups.
//
// A call to [ProcessQueue.Clear] will decrement the
// WaitGroup for each queue item ensuring execution
// resumes.
func (q *ProcessQueue[T]) Await(items ...T) {
	var awaiter sync.WaitGroup
	q.Awaitable(&awaiter, items...)
	awaiter.Wait()
}

// Awaitable adds items to the back of the queue and
// increments awaiter (sync.WaitGroup) by the number of
// items. The WaitGroup's Done function is called after
// each item has been processed. Callers can call the
// WaitGroup's Wait function to suspend execution until
// all their items have been processed, whilst not having
// to wait for other queue pushers.
//
// While the user must import sync and create a WaitGroup,
// the counter management is handled by the queue. Users
// must avoid calling awaiter.Add or awaiter.Done
// manually unless they like massive headaches. However, it
// is safe to use awaiter.Go or pass awaiter to other
// process queues.
//
// A call to [ProcessQueue.Clear] will decrement the
// WaitGroup for each queue item ensuring execution
// resumes.
func (q *ProcessQueue[T]) Awaitable(awaiter *sync.WaitGroup, items ...T) {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	if awaiter != nil {
		awaiter.Add(len(items))
	}
	q.push(items, awaiter)
}

func (q *ProcessQueue[T]) push(items []T, awaiter *sync.WaitGroup) {
	for _, item := range items {
		entry := &processQueueEntry[T]{
			item:    item,
			next:    nil,
			awaiter: awaiter,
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
		q.waiterGo.Go(q.run)
	}
}

func (q *ProcessQueue[T]) run() {
	q.mutex.Lock()

	process := func(processor func(T), item T) {
		defer recover()
		processor(item)
	}

	for !q.halted && q.size > 0 {
		item, awaiter := q.pluck()
		processor := q.processor

		q.mutex.Unlock()
		process(processor, item)
		q.mutex.Lock()

		if awaiter != nil {
			awaiter.Done()
		}
		q.waiter.Done()
	}

	q.running = false
	q.mutex.Unlock()
}

func (q *ProcessQueue[T]) pluck() (T, *sync.WaitGroup) {
	entry := q.front
	q.size--

	if q.size == 0 {
		q.front, q.back = nil, nil
	} else {
		q.front = entry.next
	}

	return entry.item, entry.awaiter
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

// WaitOnProcessing suspends execution until the queue's
// processing goroutine exits.
//
// This will either be because there are no more items in
// queue or processing was explicitly halted. Use
// [ProcessQueue.Wait] if you only want to wait for an
// empty queue.
func (q *ProcessQueue[T]) WaitOnProcessing() {
	q.waiterGo.Wait()
}

// Halt prevents the processing of queue items until
// [ProcessQueue.Continue] is called.
func (q *ProcessQueue[T]) Halt() {
	q.mutex.Lock()
	q.halted = true
	q.mutex.Unlock()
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
		q.waiterGo.Go(q.run)
	}
}

// Clear removes all items from the queue.
func (q *ProcessQueue[T]) Clear() {
	q.mutex.Lock()
	defer q.mutex.Unlock()

	for q.size > 0 {
		_, awaiter := q.pluck()
		awaiter.Done()
		q.waiter.Done()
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
