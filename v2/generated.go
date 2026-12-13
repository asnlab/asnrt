package asnrt

import (
	"fmt"
	"reflect"
	"strings"
)

// The converters asngc writes as code (converters generated): a SEQUENCE or
// SET is a struct reached through one accessor per field, a CHOICE an
// interface reached through a type switch, a list a slice. They use no
// reflection.
//
// A struct's value crosses a converter as a pointer to it (*T), as Decode
// gives it; the other values cross as they are (int32, string, []T, an
// interface).
//
// The converters of structs, CHOICEs and open types are made empty
// (NewComposite, NewChoice, NewOpenType) and given their parts in an init
// function: the parts refer to the converters of other types, which may
// refer back (a recursive type), and Go refuses package variables whose
// initialisers refer to each other.

// FieldOf is a component of a SEQUENCE or SET whose Go value is a struct T:
// one of Field, OptionalField, StructField, PointerField and SliceField,
// given to Composite.
type FieldOf[T any] interface {
	name() string
	get(v *T) any
	set(v *T, x any)
	converter() Converter
}

type fieldBase struct {
	n    string
	conv Converter
}

func (f fieldBase) name() string         { return f.n }
func (f fieldBase) converter() Converter { return f.conv }

// valueOr is x as an F, the zero F for nil.
func valueOr[F any](x any) F {
	if x == nil {
		var zero F
		return zero
	}
	return x.(F)
}

type valueField[T, F any] struct {
	fieldBase
	at func(*T) *F
}

// Field is a component held in the field at gives as a plain value: a
// mandatory number, string, slice or other value, whose zero value is
// present; or a CHOICE or open type (an interface), present or absent alike,
// nil for absent.
func Field[T, F any](name string, at func(*T) *F, conv Converter) FieldOf[T] {
	return valueField[T, F]{fieldBase{name, conv}, at}
}

func (f valueField[T, F]) get(v *T) any    { return any(*f.at(v)) }
func (f valueField[T, F]) set(v *T, x any) { *f.at(v) = valueOr[F](x) }

type optionalField[T, F any] struct {
	fieldBase
	at func(*T) **F
}

// OptionalField is an OPTIONAL or DEFAULT component held in a pointer to a
// plain value (*int32, *string), nil for absent.
func OptionalField[T, F any](name string, at func(*T) **F, conv Converter) FieldOf[T] {
	return optionalField[T, F]{fieldBase{name, conv}, at}
}

func (f optionalField[T, F]) get(v *T) any {
	p := *f.at(v)
	if p == nil {
		return nil
	}
	return any(*p)
}

func (f optionalField[T, F]) set(v *T, x any) {
	if x == nil {
		*f.at(v) = nil
		return
	}
	y := x.(F)
	*f.at(v) = &y
}

type structField[T, F any] struct {
	fieldBase
	at func(*T) *F
}

// StructField is a mandatory component whose value is a struct held in the
// field itself; it crosses its converter as a pointer to the field.
func StructField[T, F any](name string, at func(*T) *F, conv Converter) FieldOf[T] {
	return structField[T, F]{fieldBase{name, conv}, at}
}

func (f structField[T, F]) get(v *T) any { return f.at(v) }

func (f structField[T, F]) set(v *T, x any) {
	if x == nil {
		var zero F
		*f.at(v) = zero
		return
	}
	*f.at(v) = *structOf[F](x)
}

type pointerField[T, F any] struct {
	fieldBase
	at func(*T) **F
}

// PointerField is a component held in a pointer that crosses its converter
// as it is: an OPTIONAL or DEFAULT struct, a struct that refers back to the
// struct holding it, or a *big.Int. Nil is absent.
func PointerField[T, F any](name string, at func(*T) **F, conv Converter) FieldOf[T] {
	return pointerField[T, F]{fieldBase{name, conv}, at}
}

func (f pointerField[T, F]) get(v *T) any {
	p := *f.at(v)
	if p == nil {
		return nil
	}
	return p
}

func (f pointerField[T, F]) set(v *T, x any) {
	if x == nil {
		*f.at(v) = nil
		return
	}
	*f.at(v) = structOf[F](x)
}

type sliceField[T, E any] struct {
	fieldBase
	at func(*T) *[]E
}

// SliceField is an OPTIONAL or DEFAULT component held in a slice ([]byte,
// []E): nil for absent, an empty slice for present and empty.
func SliceField[T, E any](name string, at func(*T) *[]E, conv Converter) FieldOf[T] {
	return sliceField[T, E]{fieldBase{name, conv}, at}
}

func (f sliceField[T, E]) get(v *T) any {
	s := *f.at(v)
	if s == nil {
		return nil
	}
	return s
}

func (f sliceField[T, E]) set(v *T, x any) {
	if x == nil {
		*f.at(v) = nil
		return
	}
	s := x.([]E)
	if s == nil {
		// present and empty (a decoder may give a nil slice): not absent
		s = []E{}
	}
	*f.at(v) = s
}

// structOf is x, a *T or a T, as a *T.
func structOf[T any](x any) *T {
	switch v := x.(type) {
	case *T:
		return v
	case T:
		return &v
	}
	panic(NewAsn1Exception(fmt.Sprintf("a %T where a %T is expected", x, (*T)(nil)), "", nil))
}

// CompositeOf is the converter of SEQUENCE or SET as struct T, made by
// NewComposite. A value is a *T; a T is taken too.
type CompositeOf[T any] struct {
	fields []FieldOf[T]
}

// NewComposite is the converter of SEQUENCE or SET as struct T, to be given
// its fields with Fields.
func NewComposite[T any]() *CompositeOf[T] {
	c := &CompositeOf[T]{}
	register(reflect.TypeFor[T](), c)
	return c
}

// Fields gives the converter the components, in the ASN.1 type's order (the
// root, then the extension additions, groups flattened).
func (c *CompositeOf[T]) Fields(fields ...FieldOf[T]) {
	c.fields = fields
}

func (c *CompositeOf[T]) CreateComposite() any { return new(T) }

func (c *CompositeOf[T]) GetComponent(value any, index int) any {
	return c.fields[index].get(structOf[T](value))
}

func (c *CompositeOf[T]) SetComponent(value any, index int, component any) {
	c.fields[index].set(structOf[T](value), component)
}

func (c *CompositeOf[T]) ComponentConverter(index int, _ Type) Converter {
	return c.fields[index].converter()
}

func (c *CompositeOf[T]) Complete(value any) any { return value }

// AlternativeOf is an alternative of a CHOICE whose Go value is interface I:
// made by Alternative or StructAlternative, given to Choice.
type AlternativeOf[I any] interface {
	name() string
	get(v any) any
	make(x any) I
	converter() Converter
}

type valueAlternative[I, A, V any] struct {
	fieldBase
	value func(A) V
	of    func(V) I
}

// Alternative is an alternative whose Go type is A, holding a plain value of
// type V: value gives it, of makes the CHOICE value holding one.
func Alternative[I, A, V any](name string, value func(A) V, of func(V) I, conv Converter) AlternativeOf[I] {
	return valueAlternative[I, A, V]{fieldBase{name, conv}, value, of}
}

func (a valueAlternative[I, A, V]) get(v any) any { return any(a.value(v.(A))) }
func (a valueAlternative[I, A, V]) make(x any) I  { return a.of(valueOr[V](x)) }

type structAlternative[I, A, V any] struct {
	fieldBase
	value func(A) *V
	of    func(V) I
}

// StructAlternative is an alternative whose Go type is A, holding a struct
// of type V, which crosses its converter as a pointer: value gives it, of
// makes the CHOICE value holding one.
func StructAlternative[I, A, V any](name string, value func(A) *V, of func(V) I, conv Converter) AlternativeOf[I] {
	return structAlternative[I, A, V]{fieldBase{name, conv}, value, of}
}

func (a structAlternative[I, A, V]) get(v any) any { return a.value(v.(A)) }

func (a structAlternative[I, A, V]) make(x any) I {
	if x == nil {
		var zero V
		return a.of(zero)
	}
	return a.of(*structOf[V](x))
}

// ChoiceOf is the converter of CHOICE as interface I, made by NewChoice.
type ChoiceOf[I any] struct {
	index        func(I) int
	alternatives []AlternativeOf[I]
}

// NewChoice is the converter of CHOICE as interface I, to be given its
// alternatives with Alternatives.
func NewChoice[I any]() *ChoiceOf[I] {
	c := &ChoiceOf[I]{}
	register(reflect.TypeFor[I](), c)
	return c
}

// Alternatives gives the converter index, which gives the number of the
// alternative a value holds (-1 for none), and the alternatives in the
// ASN.1 type's order (the root, then the additions).
func (c *ChoiceOf[I]) Alternatives(index func(I) int, alternatives ...AlternativeOf[I]) {
	c.index, c.alternatives = index, alternatives
}

func (c *ChoiceOf[I]) Alternative(value any) int {
	v, ok := value.(I)
	if !ok {
		return -1
	}
	return c.index(v)
}

func (c *ChoiceOf[I]) AlternativeValue(value any) any {
	return c.alternatives[c.Alternative(value)].get(value)
}

func (c *ChoiceOf[I]) AlternativeConverter(index int, _ Type) Converter {
	return c.alternatives[index].converter()
}

func (c *ChoiceOf[I]) FromAlternative(index int, value any) any {
	return c.alternatives[index].make(value)
}

// Enum is the converter of ENUMERATED as E, a defined type whose values are
// the items' numbers (asngc writes a constant per item).
func Enum[E ~int32]() EnumeratedConverter {
	return enumConverter[E]{}
}

type enumConverter[E ~int32] struct{}

func (enumConverter[E]) ToNumber(value any) int    { return int(value.(E)) }
func (enumConverter[E]) FromNumber(number int) any { return E(number) }

type list[E any] struct {
	element Converter
}

// List is the converter of SEQUENCE OF and SET OF as []E, element the
// converter of the elements, which cross it as they are.
func List[E any](element Converter) ListConverter {
	return &list[E]{element}
}

func (l *list[E]) Len(value any) int                { return len(value.([]E)) }
func (l *list[E]) Element(value any, index int) any { return value.([]E)[index] }
func (l *list[E]) ElementConverter(Type) Converter  { return l.element }
func (l *list[E]) CreateList() any                  { return []E{} }
func (l *list[E]) AddElement(list any, element any) any {
	return append(list.([]E), valueOr[E](element))
}

type structList[E any] struct {
	element Converter
}

// StructList is the converter of SEQUENCE OF and SET OF as []E, E a struct:
// an element crosses its converter as a pointer to it.
func StructList[E any](element Converter) ListConverter {
	return &structList[E]{element}
}

func (l *structList[E]) Len(value any) int                { return len(value.([]E)) }
func (l *structList[E]) Element(value any, index int) any { return &value.([]E)[index] }
func (l *structList[E]) ElementConverter(Type) Converter  { return l.element }
func (l *structList[E]) CreateList() any                  { return []E{} }

func (l *structList[E]) AddElement(list any, element any) any {
	return append(list.([]E), *structOf[E](element))
}

// OpenTypeOf is the converter of a table-constrained open type whose value
// is an any, made by NewOpenType: the value of the type of the row the keys
// select (a struct as a pointer to it, as decoding gives it), or an
// OpenValue when no row of the table has the key.
type OpenTypeOf struct {
	rows         []int
	alternatives []Converter
}

// NewOpenType is the converter of a table-constrained open type, to be given
// its rows with Rows.
func NewOpenType() *OpenTypeOf {
	return &OpenTypeOf{}
}

// Rows gives the converter the alternative of each row of the table (-1
// where the row has no type), and the converters of the distinct types of
// the table's column.
func (o *OpenTypeOf) Rows(rows []int, alternatives ...Converter) {
	o.rows, o.alternatives = rows, alternatives
}

func (o *OpenTypeOf) ActualConverter(row int, _ Type) Converter {
	a := -1
	if row >= 0 && row < len(o.rows) {
		a = o.rows[row]
	}
	if a < 0 {
		panic(NewAsn1Exception(fmt.Sprintf("row %d of the table has no type", row), "", nil))
	}
	return o.alternatives[a]
}

func (o *OpenTypeOf) ToActual(value any, row int) any {
	if row >= 0 {
		return value
	}
	if ov, ok := value.(OpenValue); ok {
		return ov.v
	}
	if ov, ok := value.(*OpenValue); ok && ov != nil {
		return ov.v
	}
	return nil
}

func (o *OpenTypeOf) FromActual(actual any, row int, t Type) any {
	if row >= 0 {
		return actual
	}
	return wrapOpenValue(t, actual)
}

// Print is value, a value of t read through converter, in ASN.1 value
// notation; on an error, the error's message in angle brackets. Generated
// String methods (generate { prints TRUE }) call it.
func Print(t Type, value any, converter Converter) string {
	b := Allocate(256, AVN)
	if err := t.Encode(value, b, converter); err != nil {
		return "<" + err.Error() + ">"
	}
	return strings.TrimSpace(string(b.Bytes()))
}
