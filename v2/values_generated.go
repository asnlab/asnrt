package asnrt

import (
	"math/big"
	"reflect"
	"time"
)

var (
	bigIntType    = reflect.TypeFor[*big.Int]()
	timeType      = reflect.TypeFor[time.Time]()
	openValueType = reflect.TypeFor[OpenValue]()
)

// Equal reports whether a and b are equal values of generated types: the
// same Go types, components compared one by one, *big.Int by value,
// time.Time by instant, OpenValue by its content. A nil slice (absent) and
// an empty one (present) differ. Generated Equal methods
// (generate { equals TRUE }) call it.
func Equal(a, b any) bool {
	return equalValues(reflect.ValueOf(a), reflect.ValueOf(b))
}

func equalValues(a, b reflect.Value) bool {
	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}
	if a.Type() != b.Type() {
		return false
	}
	switch a.Type() {
	case bigIntType:
		x, y := a.Interface().(*big.Int), b.Interface().(*big.Int)
		if x == nil || y == nil {
			return x == y
		}
		return x.Cmp(y) == 0
	case timeType:
		return a.Interface().(time.Time).Equal(b.Interface().(time.Time))
	case openValueType:
		return a.Interface().(OpenValue).Equal(b.Interface().(OpenValue))
	}
	switch a.Kind() {
	case reflect.Pointer, reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return equalValues(a.Elem(), b.Elem())
	case reflect.Slice:
		if a.IsNil() != b.IsNil() || a.Len() != b.Len() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !equalValues(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Struct:
		t := a.Type()
		exported := false
		for i := 0; i < t.NumField(); i++ {
			if !t.Field(i).IsExported() {
				continue
			}
			exported = true
			if !equalValues(a.Field(i), b.Field(i)) {
				return false
			}
		}
		if !exported && t.Comparable() {
			return a.Equal(b)
		}
		return true
	}
	if a.Comparable() {
		return a.Equal(b)
	}
	return false
}

// Clone is a deep copy of v, a value of a generated type: slices, pointers
// and the structs they reach are copied, immutable values (strings,
// BitString, ObjectIdentifier, OpenValue, time.Time) shared. Generated Clone
// methods (generate { clones TRUE }) call it.
func Clone[T any](v T) T {
	c := cloneValue(reflect.ValueOf(&v).Elem())
	return c.Interface().(T)
}

func cloneValue(v reflect.Value) reflect.Value {
	if v.Type() == bigIntType {
		if v.IsNil() {
			return v
		}
		return reflect.ValueOf(new(big.Int).Set(v.Interface().(*big.Int)))
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return v
		}
		c := reflect.New(v.Type().Elem())
		c.Elem().Set(cloneValue(v.Elem()))
		return c
	case reflect.Interface:
		if v.IsNil() {
			return v
		}
		c := reflect.New(v.Type()).Elem()
		c.Set(cloneValue(v.Elem()))
		return c
	case reflect.Slice:
		if v.IsNil() {
			return v
		}
		c := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := 0; i < v.Len(); i++ {
			c.Index(i).Set(cloneValue(v.Index(i)))
		}
		return c
	case reflect.Struct:
		c := reflect.New(v.Type()).Elem()
		c.Set(v)
		t := v.Type()
		for i := 0; i < t.NumField(); i++ {
			if t.Field(i).IsExported() {
				c.Field(i).Set(cloneValue(v.Field(i)))
			}
		}
		return c
	}
	return v
}
