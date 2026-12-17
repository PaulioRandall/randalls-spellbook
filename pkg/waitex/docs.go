// Package waitex encapsulates a named set of channels used
// for waiting and signalling between goroutines.
//
// A convenience sync tool that creates and manages as many
// wait units as you like. Avoids needing to create and
// pass around a bunch of channels or sync.WaitGroups, and
// in some cases, can replace fiddle sync.Mutex and
// sync.Cond scenarios.
package waitex
