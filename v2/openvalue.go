package asnrt

// OpenValue is a value of an open type that no table gives a type to: an
// X.208 ANY or ANY DEFINED BY, an open type with no table constraint, or one
// whose table has no row for the key. It names the type of its content.
//
// To encode one, make it from the content's Go value with NewOpenValue. A
// decoder cannot know the content's type, so it keeps the content's
// encoding; the program, which knows the type (for ANY DEFINED BY, from the
// component that defines it), decodes it with Content:
//
//	msg.Body, err = asnrt.NewOpenValue(m.Num_TYPE, int64(300), m.Num_CONV)
//	…
//	n, err := decoded.Body.Content(m.Num_TYPE, m.Num_CONV, asnrt.BER)
//
// The zero OpenValue holds nothing and does not encode. An OpenValue is
// immutable.
type OpenValue struct {
	v any
}

// NewOpenValue is value, a Go value of t read through converter (a
// generated type's value with its CONV, say), as an open value of type t.
func NewOpenValue(t Type, value any, converter Converter) (OpenValue, error) {
	st, err := t.resolved()
	if err != nil {
		return OpenValue{}, err
	}
	impl, err := implementation()
	if err != nil {
		return OpenValue{}, err
	}
	v, err := impl.OpenValueOf(st, value, converter)
	if err != nil {
		return OpenValue{}, err
	}
	return OpenValue{v: v}, nil
}

// Content is the content of the open value as a value of t, the Go value
// converter builds. A content a decoder kept undecoded is decoded from its
// encoding, in rules, the rules the open value was decoded with; a content
// that names its type is converted.
func (o OpenValue) Content(t Type, converter Converter, rules EncodingRules) (any, error) {
	if o.v == nil {
		return nil, NewAsn1Exception("the zero OpenValue has no content", "", nil)
	}
	st, err := t.resolved()
	if err != nil {
		return nil, err
	}
	impl, err := implementation()
	if err != nil {
		return nil, err
	}
	return impl.OpenValueContent(o.v, st, converter, int(rules))
}

// IsZero reports whether o is the zero OpenValue, which holds nothing.
func (o OpenValue) IsZero() bool {
	return o.v == nil
}

// Equal reports whether o and other hold equal values of the same type.
func (o OpenValue) Equal(other OpenValue) bool {
	if o.v == nil || other.v == nil {
		return o.v == other.v
	}
	impl, err := implementation()
	if err != nil {
		return false
	}
	return impl.OpenValueEqual(o.v, other.v)
}

// String describes the value and its type.
func (o OpenValue) String() string {
	if o.v == nil {
		return "OpenValue{}"
	}
	impl, err := implementation()
	if err != nil {
		return "OpenValue{?}"
	}
	return impl.OpenValueString(o.v)
}

// wrapOpenValue is the open value a decoder makes of actual, of type t.
func wrapOpenValue(t Type, actual any) OpenValue {
	impl, err := implementation()
	if err != nil {
		panic(err)
	}
	return OpenValue{v: impl.WrapOpenValue(t.t, actual)}
}

type openValueConverter struct{}

// OpenValueConv is the converter of an open type with no table, whose Go
// value is an OpenValue.
var OpenValueConv OpenValueConverter = openValueConverter{}

func (openValueConverter) ActualConverter(row int, _ Type) Converter {
	panic(NewAsn1Exception("an open type with no table has no rows", "", nil))
}

func (openValueConverter) ToActual(value any, _ int) any {
	switch ov := value.(type) {
	case OpenValue:
		return ov.v
	case *OpenValue:
		if ov != nil {
			return ov.v
		}
	}
	return nil
}

func (openValueConverter) FromActual(actual any, _ int, t Type) any {
	return wrapOpenValue(t, actual)
}
