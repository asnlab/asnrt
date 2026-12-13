package asnrt

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
)

// The converters asngc writes with converters reflective: a struct's fields
// are read by reflection at first use, by their struct tags, the
// encoding/json idiom:
//
//	type GetRequest struct {
//		Header_only  bool        `asn1:"header-only"`
//		Accept_types AcceptTypes `asn1:"accept-types"`
//		Url          *string     `asn1:"url,optional"`
//	}
//
// The tag is the component's ASN.1 name, then options, comma separated:
//
//   - optional: the component is OPTIONAL or has a DEFAULT (a nil slice is
//     then absent; a pointer is always nil for absent);
//   - date: a time.Time is a DATE (otherwise a DATE-TIME);
//   - time: a string is a time type's text (UTCTime, GeneralizedTime, …);
//   - enumerated: an int32 is the number of an ENUMERATED item;
//   - octets-containing, bits-containing: the value is the value an OCTET
//     STRING or BIT STRING (CONTAINING X) contains.
//
// The converter of a field comes from its Go type: Go's own types and
// asnrt's value types have theirs; a struct or interface has the one made
// for it by Reflective, ReflectiveChoice, Composite or Choice; a defined
// type of int32 is ENUMERATED; a slice is SEQUENCE OF or SET OF. A field
// whose converter cannot come from its type (an open type's any) is given
// one with ConverterOf. Components are numbered by the fields' order.

// registry holds the converters of structs and interfaces made by
// Reflective, ReflectiveChoice, NewComposite and NewChoice, by Go type.
var registry sync.Map

func register(t reflect.Type, c Converter) {
	registry.LoadOrStore(t, c)
}

func registered(t reflect.Type) (Converter, bool) {
	return registry.Load(t)
}

// Override gives one field the converter its Go type cannot give: made by
// ConverterOf.
type Override struct {
	name string
	conv any
}

// ConverterOf gives the field of ASN.1 name name converter conv.
func ConverterOf(name string, conv Converter) Override {
	return Override{name, conv}
}

type options struct {
	optional, date, time, enumerated, octets, bits bool
}

func parseTag(tag string) (string, options) {
	parts := strings.Split(tag, ",")
	var o options
	for _, p := range parts[1:] {
		switch strings.TrimSpace(p) {
		case "optional":
			o.optional = true
		case "date":
			o.date = true
		case "time":
			o.time = true
		case "enumerated":
			o.enumerated = true
		case "octets-containing":
			o.octets = true
		case "bits-containing":
			o.bits = true
		}
	}
	return parts[0], o
}

// isComposite reports whether values of t cross converters as pointers: a
// struct made for a SEQUENCE or SET.
func isComposite(t reflect.Type) bool {
	if t.Kind() != reflect.Struct {
		return false
	}
	c, ok := registered(t)
	if !ok {
		return false
	}
	_, ok = c.(CompositeConverter)
	return ok
}

// reflectConverter is the converter of values of Go type t, with options o.
func reflectConverter(t reflect.Type, o options, override any) Converter {
	if override != nil {
		return override
	}
	if o.octets || o.bits {
		inner := o
		inner.octets, inner.bits = false, false
		if o.octets {
			return &OctetStringContainingConverter{Contained: reflectConverter(t, inner, nil)}
		}
		return &BitStringContainingConverter{Contained: reflectConverter(t, inner, nil)}
	}
	if c, ok := registered(t); ok {
		return c
	}
	switch t {
	case bigIntType:
		return BigIntConv
	case timeType:
		if o.date {
			return DateConv
		}
		return DateTimeConv
	case reflect.TypeFor[time.Duration]():
		return TimeOfDayConv
	case reflect.TypeFor[BitString]():
		return BitsConv
	case reflect.TypeFor[ObjectIdentifier]():
		return OidConv
	case reflect.TypeFor[RelativeOid]():
		return RelativeOidConv
	case reflect.TypeFor[Null]():
		return NullConv
	case openValueType:
		return OpenValueConv
	case reflect.TypeFor[[]byte]():
		return BytesConv
	case reflect.TypeFor[int32]():
		if o.enumerated {
			return Enum[int32]()
		}
		return Int32Conv
	case reflect.TypeFor[int64]():
		return Int64Conv
	case reflect.TypeFor[uint64]():
		return Uint64Conv
	case reflect.TypeFor[int]():
		return IntConv
	case reflect.TypeFor[bool]():
		return BoolConv
	case reflect.TypeFor[float64]():
		return DoubleConv
	case reflect.TypeFor[string]():
		if o.time {
			return TimeStringConv
		}
		return StringConv
	}
	switch t.Kind() {
	case reflect.Pointer:
		return reflectConverter(t.Elem(), o, nil)
	case reflect.Int32:
		return reflectEnum{t}
	case reflect.Slice:
		return &reflectList{t: t, element: reflectConverter(t.Elem(), o, nil)}
	}
	panic(NewAsn1Exception("no converter for a "+t.String()+": give one with asnrt.ConverterOf", "", nil))
}

type reflectEnum struct {
	t reflect.Type
}

func (e reflectEnum) ToNumber(value any) int { return int(reflect.ValueOf(value).Int()) }

func (e reflectEnum) FromNumber(number int) any {
	return reflect.ValueOf(number).Convert(e.t).Interface()
}

type reflectList struct {
	t       reflect.Type
	element Converter
}

func (l *reflectList) Len(value any) int { return reflect.ValueOf(value).Len() }

func (l *reflectList) Element(value any, index int) any {
	e := reflect.ValueOf(value).Index(index)
	if isComposite(l.t.Elem()) {
		return e.Addr().Interface()
	}
	return e.Interface()
}

func (l *reflectList) ElementConverter(Type) Converter { return l.element }
func (l *reflectList) CreateList() any                 { return reflect.MakeSlice(l.t, 0, 4).Interface() }

func (l *reflectList) AddElement(list any, element any) any {
	return reflect.Append(reflect.ValueOf(list), elementValue(l.t.Elem(), element)).Interface()
}

// elementValue is x, a value crossing a converter, as a value of t.
func elementValue(t reflect.Type, x any) reflect.Value {
	if x == nil {
		return reflect.Zero(t)
	}
	v := reflect.ValueOf(x)
	if v.Type() == t {
		return v
	}
	if v.Kind() == reflect.Pointer && v.Type().Elem() == t {
		return v.Elem()
	}
	if t.Kind() == reflect.Pointer && v.Type() == t.Elem() {
		p := reflect.New(t.Elem())
		p.Elem().Set(v)
		return p
	}
	if t.Kind() == reflect.Interface && v.Type().Implements(t) {
		r := reflect.New(t).Elem()
		r.Set(v)
		return r
	}
	panic(NewAsn1Exception(fmt.Sprintf("a %T where a %s is expected", x, t), "", nil))
}

// reflectField is a field of a struct, or the Value field of a CHOICE
// alternative's struct.
type reflectField struct {
	index    int
	t        reflect.Type
	opts     options
	override any
	conv     Converter
}

// get is the field of struct v (addressable) as it crosses its converter.
func (f *reflectField) get(v reflect.Value) any {
	fv := v.Field(f.index)
	switch f.t.Kind() {
	case reflect.Pointer:
		if fv.IsNil() {
			return nil
		}
		if f.t == bigIntType || isComposite(f.t.Elem()) {
			return fv.Interface()
		}
		return fv.Elem().Interface()
	case reflect.Slice:
		if f.opts.optional && fv.IsNil() {
			return nil
		}
		return fv.Interface()
	case reflect.Interface:
		return fv.Interface()
	case reflect.Struct:
		if isComposite(f.t) {
			return fv.Addr().Interface()
		}
	}
	return fv.Interface()
}

func (f *reflectField) set(v reflect.Value, x any) {
	e := elementValue(f.t, x)
	if x != nil && f.opts.optional && f.t.Kind() == reflect.Slice && e.IsNil() {
		// present and empty (a decoder may give a nil slice): not absent
		e = reflect.MakeSlice(f.t, 0, 0)
	}
	v.Field(f.index).Set(e)
}

// fields reads the exported fields of struct t; overrides by ASN.1 name.
func fields(t reflect.Type, overrides map[string]any) []*reflectField {
	var out []*reflectField
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		tag, ok := sf.Tag.Lookup("asn1")
		if !sf.IsExported() || !ok {
			continue
		}
		name, o := parseTag(tag)
		out = append(out, &reflectField{index: i, t: sf.Type, opts: o, override: overrides[name]})
	}
	return out
}

func (f *reflectField) converter() Converter {
	if f.conv == nil {
		f.conv = reflectConverter(f.t, f.opts, f.override)
	}
	return f.conv
}

type reflective[T any] struct {
	overrides map[string]any
	once      sync.Once
	fields    []*reflectField
}

// Reflective is the converter of SEQUENCE or SET as struct T, whose
// exported fields tagged asn1 are its components in the ASN.1 type's order
// (see above). A value is a *T; a T is taken too.
func Reflective[T any](overrides ...Override) CompositeConverter {
	c := &reflective[T]{overrides: map[string]any{}}
	for _, o := range overrides {
		c.overrides[o.name] = o.conv
	}
	register(reflect.TypeFor[T](), c)
	return c
}

func (c *reflective[T]) all() []*reflectField {
	c.once.Do(func() {
		c.fields = fields(reflect.TypeFor[T](), c.overrides)
		for _, f := range c.fields {
			f.converter()
		}
	})
	return c.fields
}

func (c *reflective[T]) CreateComposite() any { return new(T) }

func (c *reflective[T]) GetComponent(value any, index int) any {
	return c.all()[index].get(reflect.ValueOf(structOf[T](value)).Elem())
}

func (c *reflective[T]) SetComponent(value any, index int, component any) {
	c.all()[index].set(reflect.ValueOf(structOf[T](value)).Elem(), component)
}

func (c *reflective[T]) ComponentConverter(index int, _ Type) Converter {
	return c.all()[index].converter()
}

func (c *reflective[T]) Complete(value any) any { return value }

type reflectiveChoice[I any] struct {
	samples   []any
	overrides map[string]any
	once      sync.Once
	types     []reflect.Type
	byType    map[reflect.Type]int
	values    []*reflectField
}

// ReflectiveChoice is the converter of CHOICE as interface I, alternatives
// the zero values of its alternatives' structs in the ASN.1 type's order,
// each holding its value in a field Value tagged asn1 with the
// alternative's name (and options, as above). An Override among them gives
// an alternative's value its converter.
func ReflectiveChoice[I any](alternatives ...any) ChoiceConverter {
	c := &reflectiveChoice[I]{overrides: map[string]any{}}
	for _, a := range alternatives {
		if o, ok := a.(Override); ok {
			c.overrides[o.name] = o.conv
		} else {
			c.samples = append(c.samples, a)
		}
	}
	register(reflect.TypeFor[I](), c)
	return c
}

func (c *reflectiveChoice[I]) init() {
	c.once.Do(func() {
		c.byType = map[reflect.Type]int{}
		for i, s := range c.samples {
			t := reflect.TypeOf(s)
			c.types = append(c.types, t)
			c.byType[t] = i
			fs := fields(t, c.overrides)
			if len(fs) != 1 {
				panic(NewAsn1Exception("alternative "+t.String()+" has no field tagged asn1", "", nil))
			}
			fs[0].converter()
			c.values = append(c.values, fs[0])
		}
	})
}

func (c *reflectiveChoice[I]) Alternative(value any) int {
	c.init()
	if i, ok := c.byType[reflect.TypeOf(value)]; ok {
		return i
	}
	return -1
}

func (c *reflectiveChoice[I]) AlternativeValue(value any) any {
	i := c.Alternative(value)
	v := reflect.New(c.types[i]).Elem()
	v.Set(reflect.ValueOf(value))
	return c.values[i].get(v)
}

func (c *reflectiveChoice[I]) AlternativeConverter(index int, _ Type) Converter {
	c.init()
	return c.values[index].converter()
}

func (c *reflectiveChoice[I]) FromAlternative(index int, value any) any {
	c.init()
	v := reflect.New(c.types[index]).Elem()
	c.values[index].set(v, value)
	return v.Interface()
}
