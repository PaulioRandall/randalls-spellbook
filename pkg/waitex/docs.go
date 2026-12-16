// Package waitex allows a set of named conditions to be
// created, waited on, flagged as met, and dropped.
//
// A convenience sync tool that creates and manages as many
// wait units as you like. Avoids needing to create a bunch
// of separate sync.WaitGroups, or fiddle around with the
// sync.Mutex and sync.Cond. In most cases, the complexity
// sync.Cond and sync.Mutex pairs introduce is unnecessary.
//
// A single mutex is used to keep everything in sync, and
// shouldn't be a performance bottleneck in common use
// cases.
package waitex
