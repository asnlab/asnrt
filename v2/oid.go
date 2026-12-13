package asnrt

import (
	"math/big"
	"strconv"
	"strings"
)

// ObjectIdentifier is a value of OBJECT IDENTIFIER: its arcs, held as their
// dotted decimal text. It is immutable, comparable with == and usable as a
// map key. The zero value has no arcs, which no encoding accepts.
type ObjectIdentifier struct {
	arcs string
}

// RelativeOid is a value of RELATIVE-OID, held as ObjectIdentifier is.
type RelativeOid struct {
	arcs string
}

// NewObjectIdentifier is the object identifier of these arcs.
func NewObjectIdentifier(arcs ...uint64) ObjectIdentifier {
	return ObjectIdentifier{dotted(arcs)}
}

// NewRelativeOid is the relative object identifier of these arcs.
func NewRelativeOid(arcs ...uint64) RelativeOid {
	return RelativeOid{dotted(arcs)}
}

// ParseObjectIdentifier reads arcs written in dotted decimal, "1.2.840.113549";
// an arc may be of any size.
func ParseObjectIdentifier(text string) (ObjectIdentifier, error) {
	s, err := parseArcs(text)
	return ObjectIdentifier{s}, err
}

// ParseRelativeOid reads arcs written in dotted decimal, as
// ParseObjectIdentifier.
func ParseRelativeOid(text string) (RelativeOid, error) {
	s, err := parseArcs(text)
	return RelativeOid{s}, err
}

// MustObjectIdentifier is ParseObjectIdentifier for text known to be right,
// such as a generated constant's; it panics on an error.
func MustObjectIdentifier(text string) ObjectIdentifier {
	o, err := ParseObjectIdentifier(text)
	if err != nil {
		panic(err)
	}
	return o
}

// MustRelativeOid is ParseRelativeOid for text known to be right; it panics
// on an error.
func MustRelativeOid(text string) RelativeOid {
	o, err := ParseRelativeOid(text)
	if err != nil {
		panic(err)
	}
	return o
}

// String is the arcs in dotted decimal.
func (o ObjectIdentifier) String() string { return o.arcs }

// String is the arcs in dotted decimal.
func (o RelativeOid) String() string { return o.arcs }

// Len is the number of arcs.
func (o ObjectIdentifier) Len() int { return arcCount(o.arcs) }

// Len is the number of arcs.
func (o RelativeOid) Len() int { return arcCount(o.arcs) }

// Arcs are the arcs.
func (o ObjectIdentifier) Arcs() []*big.Int { return bigArcs(o.arcs) }

// Arcs are the arcs.
func (o RelativeOid) Arcs() []*big.Int { return bigArcs(o.arcs) }

func dotted(arcs []uint64) string {
	var b strings.Builder
	for i, a := range arcs {
		if i > 0 {
			b.WriteByte('.')
		}
		b.WriteString(strconv.FormatUint(a, 10))
	}
	return b.String()
}

func parseArcs(text string) (string, error) {
	if text == "" {
		return "", nil
	}
	parts := strings.Split(text, ".")
	for i, p := range parts {
		n, ok := new(big.Int).SetString(p, 10)
		if !ok || n.Sign() < 0 || p == "" || p[0] == '+' || p[0] == '-' {
			return "", NewAsn1Exception("not an object identifier in dotted decimal: "+strconv.Quote(text), "", nil)
		}
		parts[i] = n.String()
	}
	return strings.Join(parts, "."), nil
}

func arcCount(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, ".") + 1
}

func arcText(s string, index int) string {
	for i := 0; i < index; i++ {
		dot := strings.IndexByte(s, '.')
		s = s[dot+1:]
	}
	if dot := strings.IndexByte(s, '.'); dot >= 0 {
		return s[:dot]
	}
	return s
}

func bigArcs(s string) []*big.Int {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ".")
	out := make([]*big.Int, len(parts))
	for i, p := range parts {
		out[i], _ = new(big.Int).SetString(p, 10)
	}
	return out
}

func fromArcs(arcs []int64, big []*big.Int) string {
	var b strings.Builder
	for i, a := range arcs {
		if i > 0 {
			b.WriteByte('.')
		}
		if a < 0 && big != nil && big[i] != nil {
			b.WriteString(big[i].String())
		} else {
			b.WriteString(strconv.FormatInt(a, 10))
		}
	}
	return b.String()
}

type oidConverter struct{ relative bool }

// The converters of OBJECT IDENTIFIER as ObjectIdentifier and RELATIVE-OID
// as RelativeOid.
var (
	OidConv         OidConverter = oidConverter{false}
	RelativeOidConv OidConverter = oidConverter{true}
)

func (c oidConverter) text(value any) string {
	if c.relative {
		return value.(RelativeOid).arcs
	}
	return value.(ObjectIdentifier).arcs
}

func (c oidConverter) ArcCount(value any) int { return arcCount(c.text(value)) }

func (c oidConverter) Arc(value any, index int) int64 {
	n, err := strconv.ParseInt(arcText(c.text(value), index), 10, 64)
	if err != nil {
		return -1
	}
	return n
}

func (c oidConverter) BigArc(value any, index int) *big.Int {
	n, _ := new(big.Int).SetString(arcText(c.text(value), index), 10)
	return n
}

func (c oidConverter) FromArcs(arcs []int64, big []*big.Int) any {
	if c.relative {
		return RelativeOid{fromArcs(arcs, big)}
	}
	return ObjectIdentifier{fromArcs(arcs, big)}
}
