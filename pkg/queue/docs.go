// Package queue provides generic implementations of
// queue data structures.
//
//   - [Queue] is the simplest queue suitable for single process enviroments.
//   - [MutexQueue] is the suitable for sharing between goroutines.
//   - [ProcessQueue] is for automatic asynchronous proccessing of queue items. Also suitable for sharing between goroutines.
package queue
