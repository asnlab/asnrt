package asnrt

import (
	"math/big"
)

// Converter reaches into a Go value of an ASN.1 type. It is one of the
// families below, one per kind of type (IntegerConverter for INTEGER,
// CompositeConverter for SEQUENCE and SET, …), each with a converter per Go
// mapping. Converters of SEQUENCE, SET, CHOICE and open types are generated
// (they know their Go type); converters with no state are package variables.
// Tagged, referenced and instructed types use the converter of the type they
// stand for.
//
// Converters are safe for concurrent use.
type Converter any

// NullConverter is NULL.
type NullConverter interface {
	// CreateNull is the Go value of NULL.
	CreateNull() any
}

// BooleanConverter is BOOLEAN.
type BooleanConverter interface {
	ToBoolean(value any) bool
	FromBoolean(b bool) any
}

// CharacterStringConverter is a character string type, IRI or RELATIVE-IRI.
type CharacterStringConverter interface {
	ToText(value any) string
	FromText(text string) any
}

// TimeConverter is a time type whose Go value is its text (X.680 38).
type TimeConverter interface {
	ToTimeString(value any) string
	FromTimeString(text string) any
}

// EnumeratedConverter is ENUMERATED, by the items' numbers.
type EnumeratedConverter interface {
	ToNumber(value any) int
	FromNumber(number int) any
}

// OctetStringConverter is OCTET STRING.
type OctetStringConverter interface {
	ToOctets(value any) []byte
	FromOctets(octets []byte) any
}

// RealConverter is REAL.
type RealConverter interface {
	ToDouble(value any) float64
	FromDouble(f float64) any
}

// BitStringConverter is BIT STRING.
type BitStringConverter interface {
	ToBits(value any) BitString
	FromBits(bits BitString) any
}

// OidConverter is OBJECT IDENTIFIER and RELATIVE-OID, by their arcs.
type OidConverter interface {
	// ArcCount is the number of arcs of value.
	ArcCount(value any) int
	// Arc is arc index of value; -1 when it does not fit an int64 (BigArc
	// gives it).
	Arc(value any, index int) int64
	// BigArc is arc index of value, of any size.
	BigArc(value any, index int) *big.Int
	// FromArcs is the value of these arcs: arcs[i], or bigArcs[i] where arcs[i]
	// is -1 (bigArcs is nil when every arc fits an int64).
	FromArcs(arcs []int64, bigArcs []*big.Int) any
}

// CompositeConverter is SEQUENCE and SET, and EXTERNAL, EMBEDDED PDV and
// CHARACTER STRING through their associated SEQUENCE. Components are numbered
// as in the ASN.1 type: the root, then the extension additions. Decoding
// creates an empty value and sets each component as it is decoded; after an
// error the value holds the components decoded so far.
type CompositeConverter interface {
	// CreateComposite is a value with every component absent, to be filled by
	// SetComponent.
	CreateComposite() any
	// GetComponent is component index of value; nil when absent.
	GetComponent(value any, index int) any
	// SetComponent sets component index of value; nil is absent.
	SetComponent(value any, index int, component any)
	// ComponentConverter is the converter of component index, of type t.
	ComponentConverter(index int, t Type) Converter
	// Complete is the decoded value once every component is set: value
	// itself, unless the mapping builds a value of another kind.
	Complete(value any) any
}

// ChoiceConverter is CHOICE. Alternatives are numbered as in the ASN.1 type.
type ChoiceConverter interface {
	// Alternative is the number of the alternative value holds; -1 for none.
	Alternative(value any) int
	// AlternativeValue is the value of that alternative.
	AlternativeValue(value any) any
	// AlternativeConverter is the converter of alternative index, of type t.
	AlternativeConverter(index int, t Type) Converter
	// FromAlternative is the CHOICE value holding value in alternative index.
	FromAlternative(index int, value any) any
}

// ListConverter is SEQUENCE OF and SET OF.
type ListConverter interface {
	// Len is the number of elements of value.
	Len(value any) int
	// Element is element index of value.
	Element(value any, index int) any
	// ElementConverter is the converter of the elements, of type t.
	ElementConverter(t Type) Converter
	// CreateList is an empty list, to be filled by AddElement.
	CreateList() any
	// AddElement adds element at the end of list and gives the list.
	AddElement(list any, element any) any
}

// OpenValueConverter is an open type: a class field type with no fixed type,
// and X.208 ANY.
type OpenValueConverter interface {
	// ActualConverter is the converter of the value of row row of the
	// constraining table, of type t.
	ActualConverter(row int, t Type) Converter
	// ToActual is the value of that row's type that value holds; value itself
	// when it is an OpenValue.
	ToActual(value any, row int) any
	// FromActual is the open value holding actual, of row row's type t; row is
	// -1 when no row applies (actual is then an OpenValue).
	FromActual(actual any, row int, t Type) any
}

// The converters of Go's integers, for INTEGER: Int32Conv, Int64Conv,
// Uint64Conv, BigIntConv, and IntConv (int). The codecs know each: a value
// that does not fit the Go type is an error.
type (
	// IntConverter is INTEGER as int.
	IntConverter struct{ _ byte }
	// Int32Converter is INTEGER as int32.
	Int32Converter struct{ _ byte }
	// Int64Converter is INTEGER as int64.
	Int64Converter struct{ _ byte }
	// Uint64Converter is INTEGER as uint64.
	Uint64Converter struct{ _ byte }
	// BigIntConverter is INTEGER as *big.Int.
	BigIntConverter struct{ _ byte }
)

// The integer converters.
var (
	IntConv    = &IntConverter{}
	Int32Conv  = &Int32Converter{}
	Int64Conv  = &Int64Converter{}
	Uint64Conv = &Uint64Converter{}
	BigIntConv = &BigIntConverter{}
)

func (*IntConverter) ToInt64(value any) int64        { return int64(value.(int)) }
func (*IntConverter) FromInt64(n int64) any          { return int(n) }
func (*Int32Converter) ToInt64(value any) int64      { return int64(value.(int32)) }
func (*Int32Converter) FromInt64(n int64) any        { return int32(n) }
func (*Int64Converter) ToInt64(value any) int64      { return value.(int64) }
func (*Int64Converter) FromInt64(n int64) any        { return n }
func (*Uint64Converter) ToUint64(value any) uint64   { return value.(uint64) }
func (*Uint64Converter) FromUint64(n uint64) any     { return n }
func (*BigIntConverter) ToBigInt(value any) *big.Int { return value.(*big.Int) }
func (*BigIntConverter) FromBigInt(n *big.Int) any   { return n }

type (
	boolConverter   struct{}
	stringConverter struct{}
	bytesConverter  struct{}
	bitsConverter   struct{}
	doubleConverter struct{}
	nullConverter   struct{}
)

// The converters of Go's own types and asnrt's value types.
var (
	// BoolConv is BOOLEAN as bool.
	BoolConv BooleanConverter = boolConverter{}
	// StringConv is a character string as string (UTF-8).
	StringConv CharacterStringConverter = stringConverter{}
	// BytesConv is OCTET STRING as []byte.
	BytesConv OctetStringConverter = bytesConverter{}
	// BitsConv is BIT STRING as BitString.
	BitsConv BitStringConverter = bitsConverter{}
	// DoubleConv is REAL as float64.
	DoubleConv RealConverter = doubleConverter{}
	// NullConv is NULL as Null.
	NullConv NullConverter = nullConverter{}
)

func (boolConverter) ToBoolean(value any) bool      { return value.(bool) }
func (boolConverter) FromBoolean(b bool) any        { return b }
func (stringConverter) ToText(value any) string     { return value.(string) }
func (stringConverter) FromText(text string) any    { return text }
func (bytesConverter) ToOctets(value any) []byte    { return value.([]byte) }
func (bytesConverter) FromOctets(octets []byte) any { return octets }
func (bitsConverter) ToBits(value any) BitString    { return value.(BitString) }
func (bitsConverter) FromBits(bits BitString) any   { return bits }
func (doubleConverter) ToDouble(value any) float64  { return value.(float64) }
func (doubleConverter) FromDouble(f float64) any    { return f }
func (nullConverter) CreateNull() any               { return Null{} }

// OctetStringContainingConverter is an OCTET STRING with a contents
// constraint (OCTET STRING (CONTAINING X)) whose Go value is the contained
// value, not its octets: the value is encoded as a value of the constraint's
// type through Contained, by the constraint's ENCODED BY rules or else the
// rules in use, and those octets are the octet string. A type with no
// contained type refuses it.
type OctetStringContainingConverter struct {
	// Contained is the converter of the contained value.
	Contained Converter
}

// ToOctets is not used: the value is the contained value.
func (*OctetStringContainingConverter) ToOctets(any) []byte {
	panic("asnrt: the value of a containing octet string is its contained value")
}

// FromOctets is not used: the value is the contained value.
func (*OctetStringContainingConverter) FromOctets([]byte) any {
	panic("asnrt: the value of a containing octet string is its contained value")
}

// BitStringContainingConverter is a BIT STRING with a contents constraint
// (BIT STRING (CONTAINING X)) whose Go value is the contained value, not its
// bits, as OctetStringContainingConverter.
type BitStringContainingConverter struct {
	// Contained is the converter of the contained value.
	Contained Converter
}

// ToBits is not used: the value is the contained value.
func (*BitStringContainingConverter) ToBits(any) BitString {
	panic("asnrt: the value of a containing bit string is its contained value")
}

// FromBits is not used: the value is the contained value.
func (*BitStringContainingConverter) FromBits(BitString) any {
	panic("asnrt: the value of a containing bit string is its contained value")
}
