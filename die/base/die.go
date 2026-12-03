/*
Copyright 2026 the original author or authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package base has the bases dies embed, which give every die its methods,
// and blanks.
//
// A die is an immutable base value plus a persistent overlay of intent. Writes
// record intent (set, clear, empty) by wire path and copy only the overlay
// nodes along that path; the base is never copied. Reads apply the overlay
// along the path being read. Patches are encoded from the overlay, so they
// contain exactly what was stamped.
//
// Every die type comes in two: an immutable die, such as DeploymentDie, which
// only reads, and a mutable die, such as DeploymentDieMut, which also writes,
// in place. Blanks are immutable; [DieBase.DieStamp] passes a mutable copy to
// functions and returns an immutable die of the result. [DieBase.DieMutable]
// and [DieMutBase.DieImmutable] convert, always by copying, so an immutable
// die never sees a write.
//
// A child die returned by an accessor is attached to its root: it addresses
// into the root by path, reads never create anything, and the first write
// creates whatever the path needs. The children of an immutable die are
// immutable, and those of a mutable die mutable.
package base

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"unsafe"

	"reconciler.io/dies/v2/die/internal/core"
	"reconciler.io/dies/v2/die/internal/refs"
)

// dieOf is what immutable and mutable dies of a T share: reading.
type dieOf[T any] interface {
	Die
	LocatedAs[T]

	DieRelease() *T
}

// DieOf carries an immutable die's types for generic code: T is the die's
// value type, D its own pointer type, so its methods return the concrete
// die, and M the pointer type of its mutable counterpart. It has every method
// of an immutable die. Generic code constrains a die by it,
// D DieOf[T, D, M]; code that takes a die of any type takes a [Die].
type DieOf[T any, D DieOf[T, D, M], M DieMutOf[T, D, M]] interface {
	dieOf[T]
	ImmutableDie
	// DieFrom wraps state in a new die. It is called on a nil receiver.
	DieFrom(DieBase[*T, D, M]) D

	DieStamp(fns ...func(m M)) D
	DieStampE(fns ...func(m M) error) (D, error)
	DieStampAtomic(fns ...func(m M) error) (D, error)
	DieMutable() M
	DeepCopy() D
	DieTare() D
	Equal(o D) bool
}

// DieMutOf carries a mutable die's types for generic code, as [DieOf] does an
// immutable die's. It has every method of a mutable die.
type DieMutOf[T any, D DieOf[T, D, M], M DieMutOf[T, D, M]] interface {
	dieOf[T]
	MutableDie
	json.Unmarshaler
	// DieFrom wraps state in a new die. It is called on a nil receiver.
	DieFrom(DieMutBase[*T, D, M]) M

	DieClear() error
	DieFeed(r *T) error
	DieReplace(src LocatedAs[T]) error
	DieStamp(fns ...func(m M)) M
	DieStampE(fns ...func(m M) error) (M, error)
	DieStampAtomic(fns ...func(m M) error) (M, error)
	DieImmutable() D
	DeepCopy() M
	DieTare()
	Equal(o M) bool
}

// Die is a die of any type, immutable or mutable: the methods every die has
// that don't name its types, for functions that take any die. Handles,
// collections and nodes have some of them, but aren't dies. [DieOf] and
// [DieMutOf] have the rest, for generic code.
type Die interface {
	// MarshalJSON encodes the die's value as its presence says.
	json.Marshaler

	DiePath() Path
	DieRootType() reflect.Type
	DieRoot() Die
	DieIntent() string
	DieFields() []FieldInfo
	DieHas() bool
}

// ImmutableDie is an immutable die of any type, for functions that take only
// immutable dies, such as jigs.Jig.Of. Only the dies of [DieBase], and the
// typed and object bases that embed it, are ImmutableDies.
type ImmutableDie interface {
	Die
	dieImmutableMarker()
}

// MutableDie is a mutable die of any type, for functions that take only
// mutable dies, such as jigs.Jig.HoldMut. Only the dies of [DieMutBase], and the
// typed and object bases that embed it, are MutableDies.
type MutableDie interface {
	Die
	dieMutableMarker()
}

// IsMutable reports whether a die is a mutable die.
func IsMutable(d any) bool {
	_, ok := d.(MutableDie)
	return ok
}

// state is the state of a die, immutable or mutable, with the methods both
// have that don't need the die's value type. [DieBase] and [DieMutBase] embed
// it, rather than one the other, so that each has only its own methods:
// [DieBase.DieMutable] only on an immutable die, and [DieMutBase.DieImmutable]
// only on a mutable one.
//
// It isn't generic, so that its methods are compiled once for every die. The
// methods both bases have that need the type, which reads do, are each
// base's own, one line over the state's functions of the type: a method of a
// generic state would be compiled into a function for each die type, besides
// the bases' wrappers of it, which Go compiles either way.
type state struct {
	h  *core.Holder
	at Path
}

// The bases are of P, the pointer type of the die's value, *T, rather than
// of T: Go compiles a generic type's methods once for each shape of its type
// arguments, and every pointer type has the same shape, while every struct
// has its own. Of P, D and M, all pointers, the methods of the bases, and of
// the typed and object bases, are compiled once for every die, rather than
// once for each. dieP and dieMutP are what the bases need of D and M, by P;
// [DieOf] and [DieMutOf], by T, have it all.
type (
	dieP[P any, D dieP[P, D, M], M dieMutP[P, D, M]] interface {
		ImmutableDie
		DieFrom(DieBase[P, D, M]) D
	}
	dieMutP[P any, D dieP[P, D, M], M dieMutP[P, D, M]] interface {
		MutableDie
		json.Unmarshaler
		DieFrom(DieMutBase[P, D, M]) M
		DieImmutable() D
		DieStampAtomic(fns ...func(m M) error) (M, error)
	}
)

// elem returns the type P points to: the die's value type.
func elem[P any]() reflect.Type { return reflect.TypeFor[P]().Elem() }

// DieBase holds the state of an immutable die and provides its methods,
// which read. Immutable dies embed it by value. P is the pointer type of the
// die's value: an immutable DeploymentDie embeds
// DieBase[*Deployment, *DeploymentDie, *DeploymentDieMut].
type DieBase[P any, D dieP[P, D, M], M dieMutP[P, D, M]] struct {
	state
}

// DieMutBase holds the state of a mutable die and provides its methods. Its
// writes change the die in place, and return only an error. Mutable dies
// embed it by value, of the pointer type of their value, as [DieBase] is.
//
// The zero value is a mutable, empty die, so a die allocated by a decoder can
// be unmarshaled into.
type DieMutBase[P any, D dieP[P, D, M], M dieMutP[P, D, M]] struct {
	state
}

func wrap[P any, D dieP[P, D, M], M dieMutP[P, D, M]](h *core.Holder, at Path) D {
	if len(at) == 0 {
		h.SetRoot(func(h *core.Holder) any { return wrap[P, D, M](h, nil) })
	}
	var d D
	return d.DieFrom(DieBase[P, D, M]{state{h: h, at: at}})
}

func wrapMut[P any, D dieP[P, D, M], M dieMutP[P, D, M]](h *core.Holder, at Path) M {
	if len(at) == 0 {
		h.SetRoot(func(h *core.Holder) any { return wrapMut[P, D, M](h, nil) })
	}
	var m M
	return m.DieFrom(DieMutBase[P, D, M]{state{h: h, at: at}})
}

// BlankOf returns an immutable die of a value, such as an object with only
// its type metadata, for a blank.
func BlankOf[T any, D DieOf[T, D, M], M DieMutOf[T, D, M]](v T) D {
	return wrap[*T, D, M](&core.Holder{Base: reflect.ValueOf(v)}, nil)
}

// Blank returns an immutable, empty die.
func Blank[T any, D DieOf[T, D, M], M DieMutOf[T, D, M]]() D {
	return wrap[*T, D, M](&core.Holder{Base: reflect.Zero(reflect.TypeFor[T]())}, nil)
}

// DieValue marks a die as a location of a T, for [LocatedAs]. It does nothing.
func (*DieBase[P, D, M]) DieValue(P) {}

// DieValue is [DieBase.DieValue], of a mutable die.
func (*DieMutBase[P, D, M]) DieValue(P) {}

// dieState is how the packages of handles, jigs and unstructured dies reach
// a die's state, through the functions installed below.
type dieState interface {
	hold() *core.Holder
	dieAt() Path
	setDieState(h *core.Holder, at Path)
	dieValueType() reflect.Type
}

func (b *state) dieAt() Path { return b.at }

func (b *state) setDieState(h *core.Holder, at Path) { b.h, b.at = h, at }

func (*DieBase[P, D, M]) dieValueType() reflect.Type { return elem[P]() }

func (*DieMutBase[P, D, M]) dieValueType() reflect.Type { return elem[P]() }

func (*DieBase[P, D, M]) dieImmutableMarker() {}

func (*DieMutBase[P, D, M]) dieMutableMarker() {}

// immutableCopier is the form of [DieMutBase.DieImmutable] that doesn't name
// the die's types.
type immutableCopier interface{ dieImmutableAny() ImmutableDie }

func (b *DieMutBase[P, D, M]) dieImmutableAny() ImmutableDie { return b.DieImmutable() }

// ImmutableOf returns an immutable copy of a mutable die, as its DieImmutable
// does, for code that doesn't name the die's types, such as a client that
// decodes into a mutable die and returns the immutable die it was given.
func ImmutableOf(m MutableDie) ImmutableDie { return m.(immutableCopier).dieImmutableAny() }

// mutableCopier is the form of [DieBase.DieMutable] that doesn't name the
// die's types.
type mutableCopier interface{ dieMutableAny() MutableDie }

func (b *DieBase[P, D, M]) dieMutableAny() MutableDie { return b.DieMutable() }

// MutableOf returns a mutable copy of an immutable die, as its DieMutable
// does, for code that doesn't name the die's types.
func MutableOf(d ImmutableDie) MutableDie { return d.(mutableCopier).dieMutableAny() }

// immutableDecoder is the form of decoding into an immutable die's mutable
// die that doesn't name the die's types.
type immutableDecoder interface {
	dieUnmarshalAny(data []byte) (ImmutableDie, error)
}

func (*DieBase[P, D, M]) dieUnmarshalAny(data []byte) (ImmutableDie, error) {
	var m M
	m = m.DieFrom(DieMutBase[P, D, M]{})
	if err := m.UnmarshalJSON(data); err != nil {
		return nil, err
	}
	return m.DieImmutable(), nil
}

// UnmarshalImmutable returns a new immutable die of d's type, decoded from
// JSON as its mutable die decodes it, for code that doesn't name the die's
// types, such as a list of immutable dies. d is only its type: it may be a
// zero die.
func UnmarshalImmutable(d ImmutableDie, data []byte) (ImmutableDie, error) {
	return d.(immutableDecoder).dieUnmarshalAny(data)
}

func init() {
	core.StateOf = func(d any) (*core.Holder, Path, bool) {
		s, ok := d.(dieState)
		if !ok {
			return nil, nil, false
		}
		return s.hold(), s.dieAt(), true
	}
	core.SetState = func(d any, h *core.Holder, at Path) {
		if len(at) == 0 {
			// the die of the root, of whatever type it is
			t := reflect.TypeOf(d).Elem()
			h.SetRoot(func(h *core.Holder) any {
				root := reflect.New(t).Interface()
				root.(dieState).setDieState(h, nil)
				return root
			})
		}
		d.(dieState).setDieState(h, at)
	}
	core.ValueTypeOf = func(d any) reflect.Type { return d.(dieState).dieValueType() }
	core.IsMutable = IsMutable
}

// holdOf returns the die's holder, of a die of a value of type t. A zero
// die's is made on first use, mutable, for a decoder; an immutable die never
// writes to it.
func (b *state) holdOf(t reflect.Type) *core.Holder {
	if b.h == nil {
		b.h = refs.NewHolder(t)
	}
	return b.h
}

// refOf returns the die's state, of a die of a value of type t, for the
// functions behind its methods.
func (b *state) refOf(t reflect.Type) refs.Ref { return refs.Ref{H: b.holdOf(t), At: b.at, T: t} }

// hold returns the die's holder: see [state.holdOf].
func (b *DieBase[P, D, M]) hold() *core.Holder { return b.holdOf(elem[P]()) }

func (b *DieMutBase[P, D, M]) hold() *core.Holder { return b.holdOf(elem[P]()) }

// ref returns the die's state for the functions behind its methods.
func (b *DieBase[P, D, M]) ref() refs.Ref { return b.refOf(elem[P]()) }

func (b *DieMutBase[P, D, M]) ref() refs.Ref { return b.refOf(elem[P]()) }

// DiePath returns the location of this die within its root.
func (b *state) DiePath() Path { return b.at }

// DieRoot returns the root die this die is within, sharing its state. A root
// returns itself. Its type is the root's die type, such as *DeploymentDie
// for a die within an immutable Deployment, or *DeploymentDieMut within a
// mutable one, whose writes are writes to this die's tree. Assert it as a
// type, or as metav1.Object for an object's identity whatever its type:
// d.DieRoot().(metav1.Object).GetNamespace().
func (b *DieBase[P, D, M]) DieRoot() Die {
	if len(b.at) == 0 {
		return wrap[P, D, M](b.hold(), nil)
	}
	return RootOf(b.hold())
}

// DieRoot returns the root die this die is within: see [DieBase.DieRoot].
func (b *DieMutBase[P, D, M]) DieRoot() Die {
	if len(b.at) == 0 {
		return wrapMut[P, D, M](b.hold(), nil)
	}
	return RootOf(b.hold())
}

// RootOf returns the root die over a holder, or nil if none was made.
func RootOf(h *core.Holder) Die {
	root, _ := h.Root().(Die)
	return root
}

// DieRootType returns the type of the root value this die is within.
func (b *DieBase[P, D, M]) DieRootType() reflect.Type { return b.hold().Base.Type() }

// DieRootType is [DieBase.DieRootType], of a mutable die.
func (b *DieMutBase[P, D, M]) DieRootType() reflect.Type { return b.hold().Base.Type() }

// DieHas reports whether the value is present. A root is always present.
func (b *DieBase[P, D, M]) DieHas() bool { return core.Must(b.ref().Has()) }

// DieHas is [DieBase.DieHas], of a mutable die.
func (b *DieMutBase[P, D, M]) DieHas() bool { return core.Must(b.ref().Has()) }

// DieRelease returns a pointer to a copy of the current value.
func (b *DieBase[P, D, M]) DieRelease() P { return release[P](b.ref()) }

// DieRelease is [DieBase.DieRelease], of a mutable die.
func (b *DieMutBase[P, D, M]) DieRelease() P { return release[P](b.ref()) }

// release returns a pointer to a copy of a die's current value.
func release[P any](r refs.Ref) P {
	v := core.Must(r.Value())
	p := reflect.New(elem[P]())
	p.Elem().Set(v)
	return p.Interface().(P)
}

// DieStamp passes a mutable copy of the die to each fn, and returns an
// immutable die of the result. The copy of a root has its intent; the copy
// of a die within another, or presented by a jig, is a new root holding its
// current value, as [DieBase.DeepCopy] makes it.
func (b *DieBase[P, D, M]) DieStamp(fns ...func(m M)) D {
	return core.Must(b.DieStampE(withE(fns)...))
}

// DieStampE is [DieBase.DieStamp] for functions that can fail, such as a client
// reading into a die: it passes a mutable copy to each fn, as
// [DieBase.DieStamp] does, until one returns an error, and returns that error
// with an immutable die of the copy, as the functions left it.
//
//	current, err := DeploymentBlank.DieStampE(func(d *DeploymentDieMut) error {
//		return c.Get(ctx, key, d)
//	})
func (b *DieBase[P, D, M]) DieStampE(fns ...func(m M) error) (D, error) {
	h, err := b.ref().CopyOf(true)
	if err != nil {
		var zero D
		return zero, err
	}
	m := wrapMut[P, D, M](h, nil)
	err = runWith(m, fns)
	out, kerr := with(h, m)
	if err == nil {
		err = kerr
	}
	return wrap[P, D, M](out, nil), err
}

// DieStampAtomic is [DieBase.DieStampE] with each fn as one mutation, and
// the stamp as one transaction, as [DieMutBase.DieStampAtomic] stamps a
// mutable die: the observers of the copy are notified after each fn
// returns. If a fn, or an observer, fails, it returns this die, unchanged,
// with the error.
func (b *DieBase[P, D, M]) DieStampAtomic(fns ...func(m M) error) (D, error) {
	out, err := b.DieMutable().DieStampAtomic(fns...)
	if err != nil {
		return wrap[P, D, M](b.hold(), b.at), err
	}
	return out.DieImmutable(), nil
}

func withE[M any](fns []func(m M)) []func(M) error {
	efns := make([]func(M) error, len(fns))
	for i, fn := range fns {
		efns[i] = func(m M) error { fn(m); return nil }
	}
	return efns
}

func runWith[M any](m M, fns []func(M) error) error {
	for _, fn := range fns {
		if err := fn(m); err != nil {
			return err
		}
	}
	return nil
}

// held returns the holder of a die passed to functions, restoring the schema
// of the holder it was given if its state was replaced, as a client zeroes
// the object it decodes into.
func held(d any, was *core.Holder) *core.Holder {
	m, _, _ := core.StateOf(d)
	if m != was && m.Schema == nil {
		m.Schema = was.Schema
	}
	return m
}

// DieMutable returns a mutable copy of the die: of a root, its value and
// intent; of a die within another, or presented by a jig, a new root holding
// its current value, as [DieBase.DeepCopy] makes it. Writes to the copy never
// reach the die.
func (b *DieBase[P, D, M]) DieMutable() M {
	return wrapMut[P, D, M](core.Must(b.ref().CopyOf(true)), nil)
}

// DeepCopy returns an independent copy. The base and overlay are shared, as
// neither is ever mutated, so this is cheap. A child die, or a die presented
// by another, such as a jig or a list item, is copied as a new root holding
// its current value, without intent: the copy is unlinked from its source.
func (b *DieBase[P, D, M]) DeepCopy() D {
	return wrap[P, D, M](core.Must(b.ref().CopyOf(false)), nil)
}

// DieTare returns the die with its intent folded into its base: its current
// value becomes the value later writes are measured from, as taring a scale
// makes what is on it the new zero. Tare after a successful write, or before
// changes that should be intent of their own.
func (b *DieBase[P, D, M]) DieTare() D {
	return wrap[P, D, M](core.Must(b.ref().Tare()), nil)
}

// DieIntent describes the recorded intent, one operation per line. A jig
// records none of its own, as its writes go to its sources: its intent is
// theirs, through its bindings, operation for operation where a location is
// bound as is, and as a set of the whole value where it is bound through a
// transform or an aggregate.
func (b *DieBase[P, D, M]) DieIntent() string { return intent(b.ref()) }

// DieIntent is [DieBase.DieIntent], of a mutable die.
func (b *DieMutBase[P, D, M]) DieIntent() string { return intent(b.ref()) }

func describeIntent(n *core.Onode, p Path, lines *[]string) {
	if n == nil {
		return
	}
	switch n.Op {
	case core.OpSet:
		// an unstructured value set to nil has no value: null
		v := []byte("null")
		if n.Val.IsValid() {
			v, _ = json.Marshal(n.Val.Interface())
		}
		*lines = append(*lines, fmt.Sprintf("set %s = %s", p, v))
	case core.OpClear:
		*lines = append(*lines, fmt.Sprintf("clear %s", p))
	case core.OpEmpty:
		*lines = append(*lines, fmt.Sprintf("empty %s", p))
	}
	for _, id := range n.Order {
		describeIntent(n.Kids[id], core.ChildPath(p, n.Steps[id]), lines)
	}
}

// Equal reports whether two dies have the same [Content]: the same current
// value, as encoded, fields its type doesn't have included, and the same
// intent. Values that encode alike, such as times that differ only within a
// second, are equal.
func (b *DieBase[P, D, M]) Equal(o D) bool { return core.Must(equal(b.ref(), o)) }

// MarshalJSON encodes the current value as its presence says: values that
// were decoded as they were on the wire, fields its type doesn't have
// included, and written values as Go has them, nil and omitempty zero values
// omitted.
func (b *DieBase[P, D, M]) MarshalJSON() ([]byte, error) { return b.ref().MarshalJSON() }

// MarshalJSON is [DieBase.MarshalJSON], of a mutable die.
func (b *DieMutBase[P, D, M]) MarshalJSON() ([]byte, error) { return b.ref().MarshalJSON() }

// UnmarshalJSON fails with ErrImmutable: an immutable die can't be decoded
// into. Decode into its mutable die, such as within [DieBase.DieStampE].
func (b *DieBase[P, D, M]) UnmarshalJSON([]byte) error {
	return core.Errorf("die: decoding into an immutable %s die: %w", elem[P](), core.ErrImmutable)
}

// The methods of mutable dies: those that write, which change the die in
// place and return only an error, and those of DieBase that return a die,
// returning a mutable one.

// self returns the mutable die at this die's location.
// self returns the die whose base this is: the die itself, as every
// mutable die embeds its base first, so that the die's whole-die methods
// return it, as its field writes do; or, of a die laid out otherwise, a new
// die of the same state.
func (b *DieMutBase[P, D, M]) self() M {
	if baseFirst[P, D, M]() {
		var m M
		*(*unsafe.Pointer)(unsafe.Pointer(&m)) = unsafe.Pointer(b)
		return m
	}
	return wrapMut[P, D, M](b.hold(), b.at)
}

// baseFirsts caches, by mutable die type, whether the die embeds its base
// at its start, through bases embedding bases, as generated dies and those
// of this module do, so that a pointer to its base is a pointer to it.
var baseFirsts sync.Map

func baseFirst[P any, D dieP[P, D, M], M dieMutP[P, D, M]]() bool {
	t := reflect.TypeFor[M]()
	if v, ok := baseFirsts.Load(t); ok {
		return v.(bool)
	}
	want := reflect.TypeFor[DieMutBase[P, D, M]]()
	ok := false
	if t.Kind() == reflect.Pointer {
		for s := t.Elem(); s.Kind() == reflect.Struct && s.NumField() > 0; {
			f := s.Field(0)
			if !f.Anonymous || f.Offset != 0 {
				break
			}
			if f.Type == want {
				ok = true
				break
			}
			s = f.Type
		}
	}
	baseFirsts.Store(t, ok)
	return ok
}

// DieClear records that the value is absent: null in patches, or a removed
// element. On a root it resets to the zero value.
func (b *DieMutBase[P, D, M]) DieClear() error { return b.ref().Clear() }

// DieFeed replaces the value, with a copy of what r points to, or the zero
// value for nil. On a root die the value becomes the new base and the intent
// is discarded. On a child die the value is set as intent.
func (b *DieMutBase[P, D, M]) DieFeed(r P) error {
	v := reflect.ValueOf(r)
	if v.IsNil() {
		return b.ref().Feed(reflect.Zero(elem[P]()))
	}
	return b.ref().Feed(v.Elem())
}

// DieRebase replaces a root die's value with a copy of what r points to,
// keeping its intent, which is then over the new value: as after a
// conflict, rebasing what the die would write onto the object as the server
// now has it, to write again. Unlike decoding, or [DieMutBase.DieFeed], it
// doesn't discard the intent. It panics on a die within another.
//
//	latest, err := deployments.Get(ctx, client.KeyOf(d)) // of another client, say
//	err = d.DieRebase(latest.DieRelease())
func (b *DieMutBase[P, D, M]) DieRebase(r P) error {
	v := reflect.ValueOf(r)
	if v.IsNil() {
		return b.ref().Rebase(reflect.Zero(elem[P]()))
	}
	return b.ref().Rebase(v.Elem())
}

// DieReplace replaces the value with a copy of src's, of a die or handle of
// any root, as intent, on a root as on a child: what differs is recorded as
// writes of each change would record it, so the intent is the diff from the
// value to src's, and fields src doesn't have are cleared. When src is
// absent the value is cleared, as [DieMutBase.DieClear] does. The value is a
// copy, so later writes to src aren't seen here.
//
//	current.AggregationRule().DieReplace(desired.AggregationRule())
func (b *DieMutBase[P, D, M]) DieReplace(src LocatedAsPtr[P]) error {
	return core.ReplaceAt(b.hold(), b.at, nil, src)
}

// DieStamp passes the die itself to each fn, so their writes change it, and
// returns it.
func (b *DieMutBase[P, D, M]) DieStamp(fns ...func(m M)) M {
	return core.Must(b.DieStampE(withE(fns)...))
}

// DieStampE is [DieMutBase.DieStamp] for functions that can fail: it passes the
// die to each fn until one returns an error, and returns that error with the
// die, as the functions left it.
func (b *DieMutBase[P, D, M]) DieStampE(fns ...func(m M) error) (M, error) {
	r := b.ref()
	m := b.self()
	err := runWith(m, fns)
	if kerr := withIn(r, m); err == nil {
		err = kerr
	}
	return m, err
}

// DieStampAtomic is [DieMutBase.DieStampE] with each fn as one mutation, and
// the stamp as one transaction. The die's observers are notified after each
// fn returns, of what it wrote, rather than as it writes, so they see a
// fn's changes together; within a fn, what observers would write isn't there
// yet. What the observers write notifies as it is written; an observer that
// would rather hold its own writes stamps atomically too.
//
// If a fn, or an observer, fails, the die is rolled back to what it was
// before the stamp, whatever the fns and observers wrote and the observers
// themselves included, and the error returned; what they did outside the die
// isn't undone. An atomic stamp within a fn of another is held until that fn
// returns, and if it fails rolls back only its own changes. A jig, whose
// writes go to its source, can't be rolled back: stamp its source atomically
// instead.
func (b *DieMutBase[P, D, M]) DieStampAtomic(fns ...func(m M) error) (M, error) {
	r := b.ref()
	if r.H.View != nil {
		panic(core.Errorf("die: DieStampAtomic is not supported on a jig; use it on the jig's source"))
	}
	snap := r.H.Hold()
	m := b.self()
	var err error
	for _, fn := range fns {
		err = fn(m)
		if kerr := withIn(r, m); err == nil {
			err = kerr
		}
		if err == nil {
			err = r.H.Flush()
		}
		if err != nil {
			break
		}
	}
	return m, r.H.Release(snap, err)
}

// DieImmutable returns an immutable copy of the die: of a root, its value and
// intent; of a die within another, or presented by a jig, a new root holding
// its current value, as [DieMutBase.DeepCopy] makes it. Later writes to the
// die never reach the copy.
func (b *DieMutBase[P, D, M]) DieImmutable() D {
	return wrap[P, D, M](core.Must(b.ref().CopyOf(false)), nil)
}

// DieReadOnly returns an immutable die of the same location, sharing this
// die's state rather than copying it, as [DieMutBase.DieImmutable] does: it
// reads what is written through this die, later writes too, and is within the
// same root, so [DieBase.DieRoot] is this die's root. It lets a method written
// for the immutable die serve the mutable die too:
//
//	func (d *ConditionDieMut) IsTrue() bool { return d.DieReadOnly().IsTrue() }
func (b *DieMutBase[P, D, M]) DieReadOnly() D {
	return wrap[P, D, M](b.hold(), b.at)
}

// DeepCopy returns an independent, mutable copy: see [DieBase.DeepCopy].
func (b *DieMutBase[P, D, M]) DeepCopy() M {
	return wrapMut[P, D, M](core.Must(b.ref().CopyOf(true)), nil)
}

// DieTare folds the intent into the base, in place: see [DieBase.DieTare].
func (b *DieMutBase[P, D, M]) DieTare() {
	r := b.ref()
	core.Check(r.Replace(r.Tare()))
}

// Equal reports whether two dies have the same [Content], as
// [DieBase.Equal] does.
func (b *DieMutBase[P, D, M]) Equal(o M) bool { return core.Must(equal(b.ref(), o)) }

// UnmarshalJSON replaces the value, discarding the intent, so the die is
// what was decoded, as a die read from a server is what the server has.
// Feed the die, or stamp it, after decoding to write intent over it.
func (b *DieMutBase[P, D, M]) UnmarshalJSON(data []byte) error { return b.ref().Unmarshal(data) }

// Error is a die's error. Writes return one, for content a die can't hold,
// such as a list map with two elements of the same key, as do functions that
// encode, or take an expression or content from elsewhere, whose Must forms
// panic with it instead.
// A die's reads can't fail: content is checked where it enters. A mistake in
// the code, which doesn't depend on the data, panics with one: a root's
// operation on a die within another, a scope's location within another type,
// a write a jig doesn't bind, or a write the types don't allow. Use
// [errors.As] to tell a die's error from another, and [errors.Is] with
// [ErrImmutable], [ErrImmutableChild] or [ErrReadOnlyJig] for those.
//
// Methods that implement Kubernetes' and Go's interfaces, such as
// metav1.Object's setters, can't return an error: they panic with one, such
// as on an immutable die.
type Error = core.Error

var (
	// ErrImmutable is the error of a write to an immutable die through an
	// interface it implements, such as metav1.Object's setters: write
	// within [DieBase.DieStamp], or to a [DieBase.DieMutable] copy.
	ErrImmutable error = core.ErrImmutable
	// ErrImmutableChild is the error of a write through a child of an
	// immutable die, which would have nowhere to go: write within DieStamp.
	ErrImmutableChild error = core.ErrImmutableChild
	// ErrReadOnlyJig is the error of a write through a jig of an immutable
	// die.
	ErrReadOnlyJig error = core.ErrReadOnlyJig
)
