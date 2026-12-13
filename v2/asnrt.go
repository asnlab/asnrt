// Package asnrt is the runtime library of the Go code asngc generates from
// ASN.1: the handles of a loaded project and its types, the buffers, the
// encoding rules, the converters between Go values and ASN.1 values, and the
// value types Go lacks (BitString, ObjectIdentifier, …).
//
// The implementation (the loader, the codecs and the validator) is not in this
// module. A program gets it in one of two ways: the plugin asnrt.so, loaded at
// run time, or the implementation's source, built into the program with a
// blank import of its static package.
package asnrt

// Version is the version of this library.
const Version = "2.0.0"
