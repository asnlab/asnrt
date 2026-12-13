package asnrt

import (
	"strconv"
)

// Asn1Exception is the error of a failed encoding, decoding, validation or
// load, with the path of components to where it failed.
//
// Decoding value notation (AVN) goes on after a problem in a value and
// reports every one it finds, each located in the text: Problems. The error
// is then about the first. Decoding JSON (JER) stops at the first problem and
// locates it the same way.
type Asn1Exception struct {
	// Message says what is wrong, with the path in front of it.
	Message string
	// Path is where it failed: "items.2.id"; empty at the top value.
	Path string
	// Problems are the problems found decoding value notation or JSON, in
	// text order; empty for the other rules.
	Problems []Problem
	// Cause is the error that led to this one; nil when there is none.
	Cause error
}

// Problem is one problem in a text decoded as value notation or JSON (JER).
type Problem struct {
	// Path is where it is in the value, as Asn1Exception.Path.
	Path string
	// Start is the offset of its first character in the text, in octets of
	// the UTF-8 text from where decoding began: text[Start:End] is the
	// problem.
	Start int
	// End is the offset just after it.
	End int
	// Message says what is wrong, without the path.
	Message string
}

// String is the problem with its path in front.
func (p Problem) String() string {
	return at(p.Path) + p.Message
}

// NewAsn1Exception makes the error message at path, caused by cause (nil
// for none).
func NewAsn1Exception(message, path string, cause error) *Asn1Exception {
	return &Asn1Exception{Message: at(path) + message, Path: path, Cause: cause}
}

// NewAsn1Problems makes the error of the problems found decoding a text;
// there is at least one.
func NewAsn1Problems(problems []Problem) *Asn1Exception {
	msg := problems[0].String()
	switch n := len(problems); {
	case n == 2:
		msg += " (and 1 more problem)"
	case n > 2:
		msg += " (and " + strconv.Itoa(n-1) + " more problems)"
	}
	return &Asn1Exception{Message: msg, Path: problems[0].Path, Problems: append([]Problem(nil), problems...)}
}

// Error is the message.
func (e *Asn1Exception) Error() string {
	return e.Message
}

// Unwrap gives the cause.
func (e *Asn1Exception) Unwrap() error {
	return e.Cause
}

func at(path string) string {
	if path == "" {
		return ""
	}
	return "at " + path + ": "
}
