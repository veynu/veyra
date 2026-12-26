package veyra

import (
	"runtime"
	"weak"

	"github.com/veynu/veynu-event/pkg/go"
	"github.com/veynu/veynu/pkg/go"
)

type State = veynu.State
type Disposable = veynu.Disposable
type Flow = event.Flow
type Responder[E any] = event.Responder[E]

const (
	Continue  = event.Continue
	Stop      = event.Stop
	Active    = veynu.Active
	Disposing = veynu.Disposing
	Disposed  = veynu.Disposed
)

var (
	ErrDuplicateService = veynu.ErrDuplicateService
	ErrMissingService   = veynu.ErrMissingService
	ErrContextInactive  = veynu.ErrContextInactive
	ErrContextBusy      = veynu.ErrContextBusy
)

type inner struct {
	base veynu.Context
	bus  event.Bus
}

type Context struct{ inner *inner }

type WeakContext struct{ ptr weak.Pointer[inner] }

func (c Context) value() *inner {
	if c.inner == nil {
		return &inner{}
	}
	return c.inner
}

func (c Context) Downgrade() WeakContext { return WeakContext{weak.Make(c.inner)} }

func (w WeakContext) Upgrade() (Context, bool) {
	p := w.ptr.Value()
	return Context{p}, p != nil
}

func New() (Context, error) {
	base := veynu.New()
	bus, err := event.New(base)
	if err != nil {
		_ = base.Dispose()
		return Context{}, err
	}
	return Context{&inner{base: base, bus: bus}}, nil
}

func (c Context) Child() (Context, error) {
	base, err := c.value().base.Child()
	if err != nil {
		return Context{}, err
	}
	bus, err := event.New(base)
	if err != nil {
		_ = base.Dispose()
		return Context{}, err
	}
	return Context{&inner{base: base, bus: bus}}, nil
}

func (c Context) Isolate() (Context, error) {
	base, err := c.value().base.Isolate()
	if err != nil {
		return Context{}, err
	}
	bus, err := event.New(base)
	if err != nil {
		_ = base.Dispose()
		return Context{}, err
	}
	return Context{&inner{base: base, bus: bus}}, nil
}

func (c Context) Fork() (Context, error) {
	base, err := c.value().base.Fork()
	if err != nil {
		return Context{}, err
	}
	bus, err := event.New(base)
	if err != nil {
		_ = base.Dispose()
		return Context{}, err
	}
	return Context{&inner{base: base, bus: bus}}, nil
}

func (c Context) Extend(source Context) (Context, error) {
	if err := c.value().base.Extend(source.value().base); err != nil {
		return Context{}, err
	}
	return c, nil
}

func (c Context) Join(other Context) (Disposable, error) {
	return c.value().base.Join(other.value().base)
}

func Action[E any](handler func(E)) Responder[E] { return event.Action(handler) }

func ActionFlow[E any](handler func(E) Flow) Responder[E] { return event.ActionFlow(handler) }

func (c Context) State() State { return c.value().base.State() }

func (c Context) IsActive() bool { return c.value().base.IsActive() }

func (c Context) IsDisposed() bool { return c.value().base.IsDisposed() }

func (c Context) Dispose() error {
	defer runtime.KeepAlive(c)
	return c.value().base.Dispose()
}

func (c Context) Effect(cleanup func()) (Disposable, error) { return c.value().base.Effect(cleanup) }

func (c Context) EffectWith(setup func(Disposable) func()) (Disposable, error) {
	defer runtime.KeepAlive(c)
	return c.value().base.EffectWith(setup)
}

func (c Context) Provide[T any](value T) (Disposable, error) { return c.value().base.Provide[T](value) }

func (c Context) Get[T any]() (T, bool, error) { return c.value().base.Get[T]() }

func (c Context) Require[T any]() (T, error) { return c.value().base.Require[T]() }

func (c Context) Has[T any]() (bool, error) { return c.value().base.Has[T]() }

func (c Context) On[E any, H interface {
	func(E) | func(E) Flow | Responder[E]
}](handler H) (Disposable, error) {
	return c.value().bus.On[E](handler)
}

func (c Context) Emit[E any](e E) error {
	defer runtime.KeepAlive(c)
	return c.value().bus.Emit[E](e)
}
