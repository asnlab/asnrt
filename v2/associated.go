package asnrt

// External is a value of EXTERNAL: its associated SEQUENCE (X.680 37.5), the
// Go type asngc maps EXTERNAL to. Identification is Identification_syntax,
// Identification_presentation_context_id or
// Identification_context_negotiation; the others cannot be encoded (X.690
// 8.18). Encodings write the data value as octet-aligned, and read any of the
// three forms into Data_value.
type External struct {
	// How the data value is encoded: its abstract and transfer syntaxes.
	Identification Identification
	// OPTIONAL, nil when absent: what the data value is, for people.
	Data_value_descriptor *string
	// The data value, encoded by the transfer syntax Identification gives.
	Data_value []byte
}

// EmbeddedPdv is a value of EMBEDDED PDV: its associated SEQUENCE (X.680
// 36.5), the Go type asngc maps EMBEDDED PDV to. The data value descriptor
// is always absent.
type EmbeddedPdv struct {
	// How the data value is encoded: its abstract and transfer syntaxes.
	Identification Identification
	// OPTIONAL, and always absent (X.680 36.5).
	Data_value_descriptor *string
	// The data value, encoded by the transfer syntax Identification gives.
	Data_value []byte
}

// CharacterString is a value of CHARACTER STRING: its associated SEQUENCE
// (X.680 44.5), the Go type asngc maps CHARACTER STRING to. The data value
// descriptor is always absent.
type CharacterString struct {
	// How the string is encoded: its character abstract and transfer syntaxes.
	Identification Identification
	// OPTIONAL, and always absent (X.680 44.5).
	Data_value_descriptor *string
	// The string, encoded by the transfer syntax Identification gives.
	String_value []byte
}

// Identification is the identification of EXTERNAL, EMBEDDED PDV and
// CHARACTER STRING (X.680 36.5): one of the Identification_ structs, one
// per alternative.
type Identification interface {
	isIdentification()
}

// Identification_syntaxes is alternative syntaxes: the abstract and the
// transfer syntax.
type Identification_syntaxes struct{ Value Syntaxes }

// Identification_syntax is alternative syntax: one object identifier for
// both syntaxes.
type Identification_syntax struct{ Value ObjectIdentifier }

// Identification_presentation_context_id is alternative
// presentation-context-id, of an OSI presentation context.
type Identification_presentation_context_id struct{ Value int64 }

// Identification_context_negotiation is alternative context-negotiation.
type Identification_context_negotiation struct{ Value ContextNegotiation }

// Identification_transfer_syntax is alternative transfer-syntax: the type is
// fixed by the application.
type Identification_transfer_syntax struct{ Value ObjectIdentifier }

// Identification_fixed is alternative fixed: both syntaxes are fixed by the
// application.
type Identification_fixed struct{ Value Null }

func (Identification_syntaxes) isIdentification()                {}
func (Identification_syntax) isIdentification()                  {}
func (Identification_presentation_context_id) isIdentification() {}
func (Identification_context_negotiation) isIdentification()     {}
func (Identification_transfer_syntax) isIdentification()         {}
func (Identification_fixed) isIdentification()                   {}

// Syntaxes is the value of alternative syntaxes of an Identification.
type Syntaxes struct {
	// The abstract syntax.
	Abstract ObjectIdentifier
	// The transfer syntax.
	Transfer ObjectIdentifier
}

// ContextNegotiation is the value of alternative context-negotiation of an
// Identification.
type ContextNegotiation struct {
	// The presentation context.
	Presentation_context_id int64
	// The transfer syntax.
	Transfer_syntax ObjectIdentifier
}

// The converters of the associated types.
var (
	// ExternalConv is EXTERNAL as External.
	ExternalConv = NewComposite[External]()
	// EmbeddedPdvConv is EMBEDDED PDV as EmbeddedPdv.
	EmbeddedPdvConv = NewComposite[EmbeddedPdv]()
	// CharacterStringConv is CHARACTER STRING as CharacterString.
	CharacterStringConv = NewComposite[CharacterString]()
	// IdentificationConv is the identification CHOICE as Identification.
	IdentificationConv = NewChoice[Identification]()
	// SyntaxesConv is the SEQUENCE of alternative syntaxes as Syntaxes.
	SyntaxesConv = NewComposite[Syntaxes]()
	// ContextNegotiationConv is the SEQUENCE of alternative
	// context-negotiation as ContextNegotiation.
	ContextNegotiationConv = NewComposite[ContextNegotiation]()
)

func init() {
	ExternalConv.Fields(
		Field("identification", func(v *External) *Identification { return &v.Identification }, IdentificationConv),
		OptionalField("data-value-descriptor", func(v *External) **string { return &v.Data_value_descriptor }, StringConv),
		Field("data-value", func(v *External) *[]byte { return &v.Data_value }, BytesConv))
	EmbeddedPdvConv.Fields(
		Field("identification", func(v *EmbeddedPdv) *Identification { return &v.Identification }, IdentificationConv),
		OptionalField("data-value-descriptor", func(v *EmbeddedPdv) **string { return &v.Data_value_descriptor }, StringConv),
		Field("data-value", func(v *EmbeddedPdv) *[]byte { return &v.Data_value }, BytesConv))
	CharacterStringConv.Fields(
		Field("identification", func(v *CharacterString) *Identification { return &v.Identification }, IdentificationConv),
		OptionalField("data-value-descriptor", func(v *CharacterString) **string { return &v.Data_value_descriptor }, StringConv),
		Field("string-value", func(v *CharacterString) *[]byte { return &v.String_value }, BytesConv))
	IdentificationConv.Alternatives(identificationIndex,
		StructAlternative("syntaxes", func(v Identification_syntaxes) *Syntaxes { return &v.Value }, func(x Syntaxes) Identification { return Identification_syntaxes{x} }, SyntaxesConv),
		Alternative("syntax", func(v Identification_syntax) ObjectIdentifier { return v.Value }, func(x ObjectIdentifier) Identification { return Identification_syntax{x} }, OidConv),
		Alternative("presentation-context-id", func(v Identification_presentation_context_id) int64 { return v.Value }, func(x int64) Identification { return Identification_presentation_context_id{x} }, Int64Conv),
		StructAlternative("context-negotiation", func(v Identification_context_negotiation) *ContextNegotiation { return &v.Value }, func(x ContextNegotiation) Identification { return Identification_context_negotiation{x} }, ContextNegotiationConv),
		Alternative("transfer-syntax", func(v Identification_transfer_syntax) ObjectIdentifier { return v.Value }, func(x ObjectIdentifier) Identification { return Identification_transfer_syntax{x} }, OidConv),
		Alternative("fixed", func(v Identification_fixed) Null { return v.Value }, func(x Null) Identification { return Identification_fixed{x} }, NullConv))
	SyntaxesConv.Fields(
		Field("abstract", func(v *Syntaxes) *ObjectIdentifier { return &v.Abstract }, OidConv),
		Field("transfer", func(v *Syntaxes) *ObjectIdentifier { return &v.Transfer }, OidConv))
	ContextNegotiationConv.Fields(
		Field("presentation-context-id", func(v *ContextNegotiation) *int64 { return &v.Presentation_context_id }, Int64Conv),
		Field("transfer-syntax", func(v *ContextNegotiation) *ObjectIdentifier { return &v.Transfer_syntax }, OidConv))
}

func identificationIndex(v Identification) int {
	switch v.(type) {
	case Identification_syntaxes:
		return 0
	case Identification_syntax:
		return 1
	case Identification_presentation_context_id:
		return 2
	case Identification_context_negotiation:
		return 3
	case Identification_transfer_syntax:
		return 4
	case Identification_fixed:
		return 5
	}
	return -1
}
