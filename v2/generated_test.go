package asnrt

import (
	"math/big"
	"strings"
	"testing"
	"time"
)

// The converters of generated code, without a codec: what each gives and
// takes.

type shape interface{ isShape() }

type shape_circle struct {
	Value int64 `asn1:"circle"`
}

type shape_square struct {
	Value square `asn1:"square"`
}

func (shape_circle) isShape() {}
func (shape_square) isShape() {}

type square struct {
	Side int32 `asn1:"side"`
}

type color int32

type record struct {
	Count  int32            `asn1:"count"`
	Name   *string          `asn1:"name,optional"`
	Inner  square           `asn1:"inner"`
	Next   *record          `asn1:"next,optional"`
	List   []square         `asn1:"list"`
	Tags   []string         `asn1:"tags,optional"`
	Shape  shape            `asn1:"shape,optional"`
	Big    *big.Int         `asn1:"big,optional"`
	Color  color            `asn1:"color"`
	Day    *time.Time       `asn1:"day,optional,date"`
	When   string           `asn1:"when,time"`
	Number int32            `asn1:"number,enumerated"`
	Bits   *BitString       `asn1:"bits,optional"`
	Oid    ObjectIdentifier `asn1:"oid"`
}

var (
	squareConv = NewComposite[square]()
	shapeConv  = NewChoice[shape]()
	recordConv = NewComposite[record]()
)

func init() {
	squareConv.Fields(Field("side", func(v *square) *int32 { return &v.Side }, Int32Conv))
	shapeConv.Alternatives(func(v shape) int {
		switch v.(type) {
		case shape_circle:
			return 0
		case shape_square:
			return 1
		}
		return -1
	},
		Alternative("circle", func(v shape_circle) int64 { return v.Value }, func(x int64) shape { return shape_circle{Value: x} }, Int64Conv),
		StructAlternative("square", func(v shape_square) *square { return &v.Value }, func(x square) shape { return shape_square{Value: x} }, squareConv))
	recordConv.Fields(
		Field("count", func(v *record) *int32 { return &v.Count }, Int32Conv),
		OptionalField("name", func(v *record) **string { return &v.Name }, StringConv),
		StructField("inner", func(v *record) *square { return &v.Inner }, squareConv),
		PointerField("next", func(v *record) **record { return &v.Next }, recordConv),
		Field("list", func(v *record) *[]square { return &v.List }, StructList[square](squareConv)),
		SliceField("tags", func(v *record) *[]string { return &v.Tags }, List[string](StringConv)),
		Field("shape", func(v *record) *shape { return &v.Shape }, shapeConv),
		PointerField("big", func(v *record) **big.Int { return &v.Big }, BigIntConv),
		Field("color", func(v *record) *color { return &v.Color }, Enum[color]()),
		OptionalField("day", func(v *record) **time.Time { return &v.Day }, DateConv),
		Field("when", func(v *record) *string { return &v.When }, TimeStringConv),
		Field("number", func(v *record) *int32 { return &v.Number }, Enum[int32]()),
		OptionalField("bits", func(v *record) **BitString { return &v.Bits }, BitsConv),
		Field("oid", func(v *record) *ObjectIdentifier { return &v.Oid }, OidConv))
}

// Both kinds of converter give and take the same values.
func TestCompositeConverters(t *testing.T) {
	reflectiveConv := Reflective[record]()
	_ = ReflectiveChoice[shape](shape_circle{}, shape_square{})
	name := "n"
	day := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	bits := BitStringOf("101")
	value := &record{Count: 3, Name: &name, Inner: square{Side: 2}, List: []square{{1}, {2}},
		Shape: shape_square{Value: square{Side: 9}}, Big: big.NewInt(-5), Color: 2, Day: &day, When: "2026",
		Number: 4, Bits: &bits, Oid: MustObjectIdentifier("1.2.3")}
	for _, conv := range []CompositeConverter{recordConv, reflectiveConv} {
		want := []any{int32(3), "n", &value.Inner, nil, value.List, nil, value.Shape, value.Big, color(2), day,
			"2026", int32(4), bits, value.Oid}
		for i, w := range want {
			got := conv.GetComponent(value, i)
			if !Equal(got, w) {
				t.Errorf("%T component %d: %#v, want %#v", conv, i, got, w)
			}
		}
		if p := conv.GetComponent(value, 2).(*square); p != &value.Inner {
			t.Errorf("%T: a struct component is not a pointer to the field", conv)
		}
		// a T is taken as a *T
		if conv.GetComponent(*value, 0) != int32(3) {
			t.Errorf("%T: a struct value", conv)
		}
		built := conv.CreateComposite()
		for i := range want {
			conv.SetComponent(built, i, conv.GetComponent(value, i))
		}
		if !Equal(built, value) {
			t.Errorf("%T: built %+v, want %+v", conv, built, value)
		}
		conv.SetComponent(built, 1, nil)
		conv.SetComponent(built, 5, []string{})
		r := built.(*record)
		if r.Name != nil || r.Tags == nil || conv.GetComponent(built, 5) == nil {
			t.Errorf("%T: absent and empty", conv)
		}
		// an empty list or OCTET STRING may be decoded as a nil slice: still present
		conv.SetComponent(built, 5, []string(nil))
		if r.Tags == nil || conv.GetComponent(built, 5) == nil {
			t.Errorf("%T: a nil slice set is absent", conv)
		}
		conv.SetComponent(built, 5, nil)
		if r.Tags != nil || conv.GetComponent(built, 5) != nil {
			t.Errorf("%T: absent is not nil", conv)
		}
	}
	if _, ok := reflectiveConv.ComponentConverter(8, Type{}).(EnumeratedConverter); !ok {
		t.Error("a defined int32 type is ENUMERATED")
	}
	if reflectiveConv.ComponentConverter(9, Type{}) != DateConv || reflectiveConv.ComponentConverter(10, Type{}) != TimeStringConv {
		t.Error("the date and time options")
	}
	if _, ok := reflectiveConv.ComponentConverter(4, Type{}).(ListConverter); !ok {
		t.Error("a slice is a list")
	}
	if reflectiveConv.ComponentConverter(2, Type{}) != squareConv {
		t.Error("a struct's own converter")
	}
}

func TestChoiceConverters(t *testing.T) {
	reflective := ReflectiveChoice[shape](shape_circle{}, shape_square{})
	for _, c := range []ChoiceConverter{shapeConv, reflective} {
		v := c.FromAlternative(1, &square{Side: 4})
		if v != (shape_square{Value: square{Side: 4}}) || c.Alternative(v) != 1 {
			t.Errorf("%T: %v", c, v)
		}
		if p, ok := c.AlternativeValue(v).(*square); !ok || p.Side != 4 {
			t.Errorf("%T: a struct alternative crosses as a pointer", c)
		}
		if c.AlternativeValue(shape_circle{Value: 7}) != int64(7) || c.Alternative(nil) != -1 {
			t.Errorf("%T: circle", c)
		}
	}
}

func TestListsEnumsAndOids(t *testing.T) {
	l := StructList[square](squareConv)
	list := l.AddElement(l.AddElement(l.CreateList(), &square{1}), square{2})
	if l.Len(list) != 2 || l.Element(list, 1).(*square).Side != 2 {
		t.Errorf("%v", list)
	}
	e := Enum[color]()
	if e.FromNumber(3) != color(3) || e.ToNumber(color(5)) != 5 {
		t.Error("Enum")
	}
	o := OidConv.FromArcs([]int64{1, 2, -1}, []*big.Int{nil, nil, new(big.Int).Lsh(big.NewInt(1), 70)})
	if o.(ObjectIdentifier).String() != "1.2.1180591620717411303424" || OidConv.ArcCount(o) != 3 ||
		OidConv.Arc(o, 2) != -1 || OidConv.BigArc(o, 2).BitLen() != 71 || OidConv.Arc(o, 1) != 2 {
		t.Errorf("%v", o)
	}
	if MustObjectIdentifier("1.02.3") != NewObjectIdentifier(1, 2, 3) {
		t.Error("arcs are kept in their canonical text")
	}
	if _, err := ParseObjectIdentifier("1..2"); err == nil {
		t.Error("1..2")
	}
	if NewRelativeOid(5, 6).Len() != 2 || RelativeOidConv.FromArcs([]int64{7}, nil) != NewRelativeOid(7) {
		t.Error("RelativeOid")
	}
}

func TestTimes(t *testing.T) {
	day := time.Date(2026, 11, 27, 15, 0, 0, 0, time.UTC)
	if DateConv.ToTimeString(day) != "2026-11-27" || DateConv.FromTimeString("2026-11-27") != day.Truncate(24*time.Hour) {
		t.Error("DATE")
	}
	if DateTimeConv.ToTimeString(day) != "2026-11-27T15:00:00" || DateTimeConv.FromTimeString("2026-11-27T15:00:00") != day {
		t.Error("DATE-TIME")
	}
	d := 12*time.Hour + 30*time.Minute + 5*time.Second
	if TimeOfDayConv.ToTimeString(d) != "12:30:05" || TimeOfDayConv.FromTimeString("12:30:05") != d {
		t.Error("TIME-OF-DAY")
	}
	for _, f := range []func(){
		func() { DateConv.FromTimeString("2026-02-30") },
		func() { DateTimeConv.ToTimeString(day.Add(time.Millisecond)) },
		func() { TimeOfDayConv.ToTimeString(25 * time.Hour) },
		func() { TimeOfDayConv.FromTimeString("1:2:3") },
	} {
		func() {
			defer func() {
				if _, ok := recover().(*Asn1Exception); !ok {
					t.Error("not refused with an Asn1Exception")
				}
			}()
			f()
		}()
	}
}

func TestEqualAndClone(t *testing.T) {
	name := "a"
	v := &record{Name: &name, List: []square{{1}}, Shape: shape_square{Value: square{2}}, Big: big.NewInt(9),
		Tags: []string{}}
	c := Clone(v)
	if !Equal(c, v) || c == v || c.Name == v.Name || &c.List[0] == &v.List[0] || c.Big == v.Big {
		t.Errorf("Clone %+v", c)
	}
	*c.Name = "b"
	if Equal(c, v) {
		t.Error("a changed copy is still equal")
	}
	c = Clone(v)
	c.Tags = nil
	if Equal(c, v) {
		t.Error("absent and empty are equal")
	}
	if !Equal(big.NewInt(3), new(big.Int).SetInt64(3)) || Equal(int32(1), int64(1)) {
		t.Error("Equal on values")
	}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !Equal(at, at.In(time.FixedZone("x", 3600))) {
		t.Error("time.Time by instant")
	}
}

func TestPrintWithoutAProject(t *testing.T) {
	if s := Print(Type{}, 1, Int32Conv); !strings.HasPrefix(s, "<") {
		t.Error(s)
	}
	var o OpenValue
	if !o.IsZero() || !o.Equal(OpenValue{}) || o.String() != "OpenValue{}" {
		t.Error("the zero OpenValue")
	}
	if OpenValueConv.ToActual(o, -1) != nil {
		t.Error("the zero OpenValue holds nothing")
	}
}
