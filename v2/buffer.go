package asnrt

import (
	"strconv"

	"github.com/asnlab/asnrt/v2/spi"
)

// EncodingRules are the rules a buffer is written or read by, each with its
// object identifier (X.690 8.1, X.691 29, X.693 40, X.696 33, X.697 41), or
// none for AVN, the value notation of X.680.
type EncodingRules int

// The encoding rules.
const (
	BER EncodingRules = iota
	CER
	DER
	PER_ALIGNED
	PER_UNALIGNED
	BASIC_XER
	CANONICAL_XER
	EXTENDED_XER
	BASIC_OER
	CANONICAL_OER
	JER
	AVN
)

var rulesNames = [...]string{"BER", "CER", "DER", "PER_ALIGNED", "PER_UNALIGNED", "BASIC_XER",
	"CANONICAL_XER", "EXTENDED_XER", "BASIC_OER", "CANONICAL_OER", "JER", "AVN"}

var rulesOids = [...][]int{
	{2, 1, 1}, {2, 1, 2, 0}, {2, 1, 2, 1}, {2, 1, 3, 0, 0}, {2, 1, 3, 0, 1}, {2, 1, 5, 0},
	{2, 1, 5, 1}, {2, 1, 5, 2}, {2, 1, 6, 0}, {2, 1, 6, 1}, {2, 1, 7, 0}, nil}

// String is the rules' name, as the constant's.
func (r EncodingRules) String() string {
	if r < 0 || int(r) >= len(rulesNames) {
		return "EncodingRules(" + strconv.Itoa(int(r)) + ")"
	}
	return rulesNames[r]
}

// Oid is the rules' object identifier as arcs; nil for AVN.
func (r EncodingRules) Oid() []int {
	if r < 0 || int(r) >= len(rulesOids) || rulesOids[r] == nil {
		return nil
	}
	return append([]int(nil), rulesOids[r]...)
}

// BitOriented reports whether an encoding is a string of bits (PER) rather
// than of octets.
func (r EncodingRules) BitOriented() bool {
	return r == PER_ALIGNED || r == PER_UNALIGNED
}

// Asn1Buffer is where an encoding is written or read: a string of octets
// (BER, OER, XER, JER, AVN; text is UTF-8) or of bits (PER), by the encoding
// rules it is made with. It has one position for both writing and reading. A
// buffer made by Allocate grows as needed; one made by Wrap is read from its
// start.
//
// A buffer is used by one goroutine at a time.
type Asn1Buffer struct {
	b spi.Buffer
}

// Allocate makes an empty buffer to encode into, with room for length octets
// to start with.
func Allocate(length int, rules EncodingRules) *Asn1Buffer {
	return &Asn1Buffer{b: spi.Buffer{Rules: int(rules), Data: make([]byte, max(length, 16))}}
}

// Wrap makes a buffer to decode bytes from. The bytes are not copied.
func Wrap(bytes []byte, rules EncodingRules) *Asn1Buffer {
	return &Asn1Buffer{b: spi.Buffer{Rules: int(rules), Data: bytes, Limit: 8 * int64(len(bytes))}}
}

// Validating asks every encoding with this buffer to validate the value
// first, and every decoding to validate the value decoded (Type.Validate).
// Without it, codecs check only what the encoding depends on. It returns the
// buffer.
func (b *Asn1Buffer) Validating() *Asn1Buffer {
	b.b.Validating = true
	return b
}

// Readable asks AVN to write for people: a type field of an object in ASN.1
// type notation and a value set field as a value set, instead of as values of
// ASN1-Runtime.Asn1Type and Constraint. What is written so is not meant to be
// read back. The other encoding rules ignore it. It returns the buffer.
func (b *Asn1Buffer) Readable() *Asn1Buffer {
	b.b.Readable = true
	return b
}

// Rules are the buffer's encoding rules.
func (b *Asn1Buffer) Rules() EncodingRules {
	return EncodingRules(b.b.Rules)
}

// BitPosition is the position in bits: after a decoding, how far it read.
func (b *Asn1Buffer) BitPosition() int64 {
	return b.b.Position
}

// RemainingBits are the bits that remain to be read: after a decoding, those
// it left.
func (b *Asn1Buffer) RemainingBits() int64 {
	return b.b.Limit - b.b.Position
}

// Bytes is a copy of what was written, padded with zero bits to whole octets.
func (b *Asn1Buffer) Bytes() []byte {
	n := (max(b.b.Limit, b.b.Position) + 7) / 8
	out := make([]byte, n)
	copy(out, b.b.Data)
	return out
}
