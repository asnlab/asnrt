package asnrt

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestBitStrings(t *testing.T) {
	b := NewBitString([]byte{0xFF, 0xFF}, 10)
	if b.Len() != 10 || !bytes.Equal(b.Bytes(), []byte{0xFF, 0xC0}) || b.String() != "'1111111111'B" {
		t.Errorf("%v %x", b, b.Bytes())
	}
	if BitStringOf("1111111111") != b {
		t.Error("the same bits are not ==")
	}
	if !b.Bit(9) || BitStringOf("10").Bit(1) {
		t.Error("Bit")
	}
	var zero BitString
	if zero.Len() != 0 || zero.String() != "''B" {
		t.Errorf("zero value %v", zero)
	}
	defer func() {
		if recover() == nil {
			t.Error("17 bits of 2 octets")
		}
	}()
	NewBitString([]byte{0, 0}, 17)
}

func TestEncodingRules(t *testing.T) {
	if PER_UNALIGNED.String() != "PER_UNALIGNED" || !PER_ALIGNED.BitOriented() || BER.BitOriented() {
		t.Error("names or orientation")
	}
	if !slices.Equal(CANONICAL_OER.Oid(), []int{2, 1, 6, 1}) || AVN.Oid() != nil {
		t.Error("oids")
	}
}

func TestBuffers(t *testing.T) {
	b := Wrap([]byte{1, 2, 3}, BER)
	if b.Rules() != BER || b.RemainingBits() != 24 || b.BitPosition() != 0 || !bytes.Equal(b.Bytes(), []byte{1, 2, 3}) {
		t.Error("wrapped buffer")
	}
	if a := Allocate(0, PER_ALIGNED).Validating().Readable(); len(a.Bytes()) != 0 || !a.b.Validating || !a.b.Readable {
		t.Error("allocated buffer")
	}
}

func TestExceptions(t *testing.T) {
	e := NewAsn1Exception("too long", "items.2", errors.New("cause"))
	if e.Error() != "at items.2: too long" || e.Path != "items.2" || errors.Unwrap(e).Error() != "cause" {
		t.Errorf("%v", e)
	}
	p := NewAsn1Problems([]Problem{{Path: "a", Message: "x"}, {Message: "y"}, {Message: "z"}})
	if p.Error() != "at a: x (and 2 more problems)" || len(p.Problems) != 3 {
		t.Errorf("%v", p)
	}
}

func TestTheZeroHandles(t *testing.T) {
	var ty Type
	if err := ty.Encode(1, Allocate(1, BER), IntConv); err == nil || !strings.Contains(err.Error(), "zero Type") {
		t.Errorf("zero Type: %v", err)
	}
	var p Project
	if err := p.Load(); err == nil {
		t.Error("zero Project loads")
	}
}
