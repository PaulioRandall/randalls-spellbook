// Package queue provides generic implementations of
// synchronised queue data structures.
//
//   - [Queue] is simple and suitable for sharing between goroutines.
//   - [ProcessQueue] is for automatic asynchronous proccessing of queue items.
//   - [BlockingQueue] suspends execution of goroutines taking items until there are items to take.
package queue
