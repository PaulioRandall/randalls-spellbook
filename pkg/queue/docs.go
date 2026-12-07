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
package queue
