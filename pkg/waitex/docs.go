// Package waitex allows a set of named conditions to be
// created, waited on, flagged as met, and dropped.
//
// A convenience sync tool that creates and manages as many
// wait units as you like. A single mutex is used to keep
// everything in sync, and shouldn't be a performance
// bottleneck in common use cases.
package waitex
