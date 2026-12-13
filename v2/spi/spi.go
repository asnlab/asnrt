// Package spi holds the interfaces the runtime library's implementation
// provides to package asnrt. Programs and generated code do not use it: they
// use package asnrt, whose handles call through these interfaces.
//
// The implementation registers itself with Register from an init function:
// the plugin asnrt.so's, run when package asnrt loads the plugin, or that of
// the implementation's static package, imported by the program.
package spi

import "sync"

// Implementation is the runtime library's implementation: the loader, the
// codecs and the validator.
type Implementation interface {
	// Version is the version of package asnrt the implementation was built
	// with; package asnrt refuses an implementation of another version.
	Version() string

	// LoadProject opens the meta file of project name, checks it and the
	// fingerprint of the model it holds, and links the model.
	LoadProject(name string, meta []byte, fingerprint string) (Project, error)

	// WrapOpenValue is the open value holding actual, a value of t as the
	// implementation decodes the content of an open type that no table gives
	// a type to.
	WrapOpenValue(t Type, actual any) any

	// OpenValueOf is the open value holding value, a value of t read through
	// converter.
	OpenValueOf(t Type, value any, converter any) (any, error)

	// OpenValueContent is the content of open, an open value, as a value of t
	// built through converter; a content kept undecoded is decoded by rules.
	OpenValueContent(open any, t Type, converter any, rules int) (any, error)

	// OpenValueEqual reports whether open values a and b hold equal values of
	// the same type.
	OpenValueEqual(a, b any) bool

	// OpenValueString is open in value notation, with its type.
	OpenValueString(open any) string
}

// Project is a loaded project.
type Project interface {
	// Name is the project's name.
	Name() string

	// Type is the type of entry id of the project's types, or the type
	// written inside it that path reaches: component and alternative names,
	// "*" for the element of a list, "#<row>" for the type of a row of a
	// table-constrained open type, "#contained" for a contained type.
	Type(id int, path ...string) (Type, error)

	// ValueType is the type of entry id of the project's values, or the type
	// written inside it that path reaches, as for Type.
	ValueType(id int, path ...string) (Type, error)

	// Value is the value of entry id of the project's values, built through
	// converter.
	Value(id int, converter any) (any, error)

	// TypeNamed is the type assigned to name in module module.
	TypeNamed(module, name string) (Type, error)
}

// Type is a type of a loaded project. Its methods are safe for concurrent
// use; a Buffer is used by one at a time.
type Type interface {
	// Name is the type's reference, module.name, or a description of a type
	// with no name.
	Name() string

	// Encode encodes value, read through converter, into buffer.
	Encode(value any, buffer *Buffer, converter any) error

	// Decode decodes a value from buffer, built through converter.
	Decode(buffer *Buffer, converter any) (any, error)

	// Validate checks value, read through converter.
	Validate(value any, converter any) error

	// DefaultValue is the DEFAULT value of component component of the type,
	// a SEQUENCE or SET, built through converter.
	DefaultValue(component string, converter any) (any, error)
}

// Buffer is the state of an asnrt.Asn1Buffer: what the implementation reads
// and writes. Package asnrt keeps it out of programs' reach.
type Buffer struct {
	// Rules is the buffer's encoding rules (asnrt.EncodingRules).
	Rules int
	// Data holds the encoding; its length is the buffer's capacity.
	Data []byte
	// Position is the position in bits, for both writing and reading.
	Position int64
	// Limit is the end in bits of what can be read: the end of what was
	// written, or of the wrapped octets.
	Limit int64
	// Validating asks for values to be validated before encoding and after
	// decoding.
	Validating bool
	// Readable asks AVN to write type and value set fields in ASN.1 notation.
	Readable bool
	// Carried belongs to the implementation: what an encoding with this
	// buffer leaves for a decoding with it.
	Carried any
}

// Bridge holds the functions package asnrt gives the implementation to cross
// between its handles and these interfaces. Package asnrt sets them from its
// init, before any implementation is registered.
var Bridge struct {
	// WrapType makes an asnrt.Type of t.
	WrapType func(t Type) any
	// UnwrapType gives the Type an asnrt.Type holds, its project loaded; nil
	// for another value, or when the project does not load.
	UnwrapType func(t any) Type
	// UnwrapBuffer gives the Buffer an *asnrt.Asn1Buffer holds; nil for
	// another value.
	UnwrapBuffer func(b any) *Buffer
}

var (
	mu   sync.Mutex
	impl Implementation
)

// Register makes impl the runtime library's implementation. The first
// registration wins: a program has one implementation.
func Register(i Implementation) {
	mu.Lock()
	defer mu.Unlock()
	if impl == nil {
		impl = i
	}
}

// Registered is the implementation registered; nil before one is.
func Registered() Implementation {
	mu.Lock()
	defer mu.Unlock()
	return impl
}
