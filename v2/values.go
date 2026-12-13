package asnrt

import (
	"strconv"
	"strings"
)

// Null is the value of NULL.
type Null struct{}

// String is NULL's value notation.
func (Null) String() string {
	return "NULL"
}

// BitString is a value of BIT STRING: a string of bits, the first the most
// significant bit of the first octet. It is immutable and comparable with ==.
// The zero value is the empty string of bits.
type BitString struct {
	bytes  string
	length int
}

// NewBitString is the first length bits of bytes. It panics when bytes holds
// fewer.
func NewBitString(bytes []byte, length int) BitString {
	if length < 0 || int64(length) > 8*int64(len(bytes)) {
		panic("asnrt: bit string of length " + strconv.Itoa(length) + " for " + strconv.Itoa(len(bytes)) + " octets")
	}
	b := make([]byte, (length+7)/8)
	copy(b, bytes)
	if length%8 != 0 {
		b[len(b)-1] &= byte(0xFF << (8 - length%8))
	}
	return BitString{bytes: string(b), length: length}
}

// BitStringOf is the bits written as binary digits: "0110". It panics on
// another character.
func BitStringOf(digits string) BitString {
	b := make([]byte, (len(digits)+7)/8)
	for i := 0; i < len(digits); i++ {
		switch digits[i] {
		case '1':
			b[i/8] |= 0x80 >> (i % 8)
		case '0':
		default:
			panic("asnrt: not a binary digit: " + strconv.Quote(digits[i:i+1]))
		}
	}
	return BitString{bytes: string(b), length: len(digits)}
}

// Len is the number of bits.
func (b BitString) Len() int {
	return b.length
}

// Bit is bit i. It panics when i is out of range.
func (b BitString) Bit(i int) bool {
	if i < 0 || i >= b.length {
		panic("asnrt: bit " + strconv.Itoa(i) + " of a bit string of length " + strconv.Itoa(b.length))
	}
	return b.bytes[i/8]&(0x80>>(i%8)) != 0
}

// Bytes is a copy of the bits in octets, the last padded with zero bits.
func (b BitString) Bytes() []byte {
	return []byte(b.bytes)
}

// Binary is the bits as binary digits.
func (b BitString) Binary() string {
	var sb strings.Builder
	sb.Grow(b.length)
	for i := 0; i < b.length; i++ {
		if b.Bit(i) {
			sb.WriteByte('1')
		} else {
			sb.WriteByte('0')
		}
	}
	return sb.String()
}

// String is the bits in value notation: '0110'B.
func (b BitString) String() string {
	return "'" + b.Binary() + "'B"
}
