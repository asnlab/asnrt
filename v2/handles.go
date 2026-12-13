package asnrt

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"sync"

	"github.com/asnlab/asnrt/v2/spi"
)

func init() {
	spi.Bridge.WrapType = func(t spi.Type) any { return Type{t: t} }
	spi.Bridge.UnwrapType = func(t any) spi.Type {
		h, ok := t.(Type)
		if !ok {
			return nil
		}
		if l, ok := h.t.(*lazyType); ok {
			r, _ := l.get()
			return r
		}
		return h.t
	}
	spi.Bridge.UnwrapBuffer = func(b any) *spi.Buffer {
		if h, ok := b.(*Asn1Buffer); ok && h != nil {
			return &h.b
		}
		return nil
	}
}

// Project is a project compiled by asndt: its runtime model, read from its
// meta file. Generated code makes one per project with NewProject, and a
// Type of it for each ASN.1 type.
//
// A Project is safe for concurrent use.
type Project struct {
	p *projectRef
}

type projectRef struct {
	name        string
	fingerprint string
	meta        func() ([]byte, error)
	load        func() (spi.Project, error)
}

// NewProject is project name, whose meta file meta gives, holding the model
// whose fingerprint is fingerprint. Generated code makes it; nothing is read
// until a type of the project is first used, and the project is loaded once.
func NewProject(name, fingerprint string, meta func() ([]byte, error)) Project {
	r := &projectRef{name: name, fingerprint: fingerprint, meta: meta}
	r.load = sync.OnceValues(func() (spi.Project, error) {
		impl, err := implementation()
		if err != nil {
			return nil, err
		}
		bytes, err := r.meta()
		if err != nil {
			return nil, NewAsn1Exception("cannot read meta file "+r.name+".meta: "+err.Error(), "", err)
		}
		return impl.LoadProject(r.name, bytes, r.fingerprint)
	})
	return Project{p: r}
}

// LoadProject reads the meta file of project name from r and loads it at
// once, checking that it holds the model whose fingerprint is fingerprint.
func LoadProject(name string, r io.Reader, fingerprint string) (Project, error) {
	bytes, err := io.ReadAll(r)
	if err != nil {
		return Project{}, NewAsn1Exception("cannot read meta file "+name+".meta: "+err.Error(), "", err)
	}
	p := NewProject(name, fingerprint, func() ([]byte, error) { return bytes, nil })
	if err := p.Load(); err != nil {
		return Project{}, err
	}
	return p, nil
}

// Name is the project's name.
func (p Project) Name() string {
	if p.p == nil {
		return ""
	}
	return p.p.name
}

// Load loads the project now, if it is not loaded yet, and gives the error
// of the load.
func (p Project) Load() error {
	if p.p == nil {
		return errZeroProject
	}
	_, err := p.p.load()
	return err
}

// Type is the type of entry id of the project's types, or the type written
// inside it that path reaches: component and alternative names, "*" for the
// element of a SEQUENCE OF or SET OF, "#<row>" for the type of a row of a
// table-constrained open type, "#contained" for the type X of
// (CONTAINING X). Generated code holds it in a package variable; nothing is
// loaded until it is used.
func (p Project) Type(id int, path ...string) Type {
	return Type{t: &lazyType{project: p.p, id: id, path: path}}
}

// ValueType is the type of entry id of the project's values, or the type
// written inside it that path reaches, as for Type.
func (p Project) ValueType(id int, path ...string) Type {
	return Type{t: &lazyType{project: p.p, id: id, path: path, ofValue: true}}
}

// Value is the value of entry id of the project's values, built through
// converter. It loads the project.
func (p Project) Value(id int, converter Converter) (any, error) {
	if p.p == nil {
		return nil, errZeroProject
	}
	sp, err := p.p.load()
	if err != nil {
		return nil, err
	}
	return sp.Value(id, converter)
}

// ValueOf is Project.Value as a T: what generated code gives for a value
// with no Go literal, a new copy at each call.
func ValueOf[T any](p Project, id int, converter Converter) (T, error) {
	var zero T
	v, err := p.Value(id, converter)
	if err != nil {
		return zero, err
	}
	if v == nil {
		return zero, nil
	}
	t, ok := v.(T)
	if !ok {
		return zero, NewAsn1Exception(fmt.Sprintf("value %d of project %s is a %T, not a %T", id, p.Name(), v, zero), "", nil)
	}
	return t, nil
}

// TypeNamed is the type assigned to name in ASN.1 module module, which loads
// the project.
func (p Project) TypeNamed(module, name string) (Type, error) {
	if p.p == nil {
		return Type{}, errZeroProject
	}
	sp, err := p.p.load()
	if err != nil {
		return Type{}, err
	}
	t, err := sp.TypeNamed(module, name)
	if err != nil {
		return Type{}, err
	}
	return Type{t: t}, nil
}

var (
	errZeroProject = errors.New("asnrt: the zero Project")
	errZeroType    = errors.New("asnrt: the zero Type")
)

// Type is an ASN.1 type of a project. Encode, Decode and Validate take a
// value through the converter of its Go type, generated beside it.
//
// A Type is safe for concurrent use; the buffers given to it are used by one
// goroutine at a time.
type Type struct {
	t spi.Type
}

// Name is the type's reference, module.name.
func (t Type) Name() string {
	if t.t == nil {
		return ""
	}
	return t.t.Name()
}

// Encode encodes value into buffer by the buffer's encoding rules, reading it
// through converter. The error is an *Asn1Exception, with the path to the
// value that failed.
func (t Type) Encode(value any, buffer *Asn1Buffer, converter Converter) error {
	if t.t == nil {
		return errZeroType
	}
	return t.t.Encode(value, &buffer.b, converter)
}

// Decode decodes a value from buffer by the buffer's encoding rules, building
// it through converter. The error is an *Asn1Exception, with the path to the
// value that failed.
func (t Type) Decode(buffer *Asn1Buffer, converter Converter) (any, error) {
	if t.t == nil {
		return nil, errZeroType
	}
	return t.t.Decode(&buffer.b, converter)
}

// Validate checks that value, read through converter, is a valid value of
// this type: its constraints, the relation tables of its table constraints,
// its mandatory components. Encoding and decoding check only what the
// encoding depends on, unless the buffer asks for validation
// (Asn1Buffer.Validating). The error is an *Asn1Exception, with the path to
// the first value that is not valid.
func (t Type) Validate(value any, converter Converter) error {
	if t.t == nil {
		return errZeroType
	}
	return t.t.Validate(value, converter)
}

// resolved is the spi.Type behind t, its project loaded.
func (t Type) resolved() (spi.Type, error) {
	if t.t == nil {
		return nil, errZeroType
	}
	if l, ok := t.t.(*lazyType); ok {
		return l.get()
	}
	return t.t, nil
}

// DefaultValue is the DEFAULT value of component component of the type, a
// SEQUENCE or SET, built through converter.
func (t Type) DefaultValue(component string, converter Converter) (any, error) {
	if t.t == nil {
		return nil, errZeroType
	}
	return t.t.DefaultValue(component, converter)
}

// DefaultOf is Type.DefaultValue as a T: what generated code gives for a
// DEFAULT value with no Go literal, a new copy at each call.
func DefaultOf[T any](t Type, component string, converter Converter) (T, error) {
	var zero T
	v, err := t.DefaultValue(component, converter)
	if err != nil {
		return zero, err
	}
	if v == nil {
		return zero, nil
	}
	r, ok := v.(T)
	if !ok {
		return zero, NewAsn1Exception(fmt.Sprintf("the default of %s.%s is a %T, not a %T", t.Name(), component, v, zero), "", nil)
	}
	return r, nil
}

// lazyType is a type of a project not loaded yet: it loads the project when
// first used.
type lazyType struct {
	project *projectRef
	id      int
	path    []string
	ofValue bool
	once    sync.Once
	t       spi.Type
	err     error
}

func (l *lazyType) get() (spi.Type, error) {
	l.once.Do(func() {
		if l.project == nil {
			l.err = errZeroProject
			return
		}
		sp, err := l.project.load()
		if err != nil {
			l.err = err
			return
		}
		if l.ofValue {
			l.t, l.err = sp.ValueType(l.id, l.path...)
		} else {
			l.t, l.err = sp.Type(l.id, l.path...)
		}
	})
	return l.t, l.err
}

func (l *lazyType) Name() string {
	t, err := l.get()
	if err != nil {
		name := "type " + strconv.Itoa(l.id)
		if l.ofValue {
			name = "the type of value " + strconv.Itoa(l.id)
		}
		if l.project != nil {
			name = l.project.name + " " + name
		}
		return name
	}
	return t.Name()
}

func (l *lazyType) Encode(value any, buffer *spi.Buffer, converter any) error {
	t, err := l.get()
	if err != nil {
		return err
	}
	return t.Encode(value, buffer, converter)
}

func (l *lazyType) Decode(buffer *spi.Buffer, converter any) (any, error) {
	t, err := l.get()
	if err != nil {
		return nil, err
	}
	return t.Decode(buffer, converter)
}

func (l *lazyType) DefaultValue(component string, converter any) (any, error) {
	t, err := l.get()
	if err != nil {
		return nil, err
	}
	return t.DefaultValue(component, converter)
}

func (l *lazyType) Validate(value any, converter any) error {
	t, err := l.get()
	if err != nil {
		return err
	}
	return t.Validate(value, converter)
}
