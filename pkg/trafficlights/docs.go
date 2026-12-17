// Package trafficlights encapsulates a named set of
// signal heads used for waiting and signalling between
// goroutines.
//
// A convenience sync tool that creates and manages many
// chan-bool pairs at once. Avoids needing to create and
// pass around a bunch of channels, bool flags, or wait
// groups. In some cases, you may be able to replace
// Cond-Mutex pairs.
//
// This package does not provide resource locking or
// mutually exclusive sync features, just signalling and
// waiting similar to traffic light systems.
package trafficlights
