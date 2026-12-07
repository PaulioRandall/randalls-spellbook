// Package queue provides generic implementations of
// synchronised queue data structures.
//
//   - [Queue] is simple and suitable for sharing between goroutines.
//   - [ProcessQueue] is for automatic asynchronous proccessing of queue items.
//   - [BlockingQueue] suspends execution of goroutines pulling items while the queue is empty.
//
// I encourage plundering my code for vendoring,
// improvement, and bespoke adaptions. For this purpose,
// I've coded each queue without dependency on each other
// or external libraries.
//
// TODO
//
//	AwaitingQueue: goroutines push items onto the queue
//	then call q.Await to suspend execution until all the
//	items they pushed on have been processed, instead of
//	waiting for all queue items or setting up a custom
//	wait group.
package queue
