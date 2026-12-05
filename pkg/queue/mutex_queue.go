package queue

import (
	"sync"
)

// MutexQueue is a generic queue data structure implemented
// as a singly linked list with mutex synchronisation.
type MutexQueue[T any] struct {
	que   Queue[T]
	mutex sync.Mutex
}

// Push adds items to the back of the queue. The items are
// added in the order passed.
func (mq *MutexQueue[T]) Push(items ...T) {
	mq.mutex.Lock()
	defer mq.mutex.Unlock()
	mq.que.Push(items...)
}

// Take removes and returns the item at the front of the
// queue. False is returned only if the queue is empty.
func (mq *MutexQueue[T]) Take() (T, bool) {
	mq.mutex.Lock()
	defer mq.mutex.Unlock()
	return mq.que.Take()
}

// Clear removes all items from the queue.
func (mq *MutexQueue[T]) Clear() {
	mq.mutex.Lock()
	defer mq.mutex.Unlock()
	mq.que.Clear()
}

// List returns the queue as a list of items. The queue is
// not modified but will acquire the lock.
func (mq *MutexQueue[T]) List() []T {
	mq.mutex.Lock()
	defer mq.mutex.Unlock()
	return mq.que.List()
}

// Empty returns true if the queue contains no items.
func (mq *MutexQueue[T]) Empty() bool {
	return mq.que.Empty()
}

// Size returns the number of items in the queue.
func (mq *MutexQueue[T]) Size() int {
	return mq.que.Size()
}
