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

type Context struct {
	base    veynu.Context
	emitter *event.Emitter
}

type WeakContext struct {
	base    veynu.WeakContext
	emitter weak.Pointer[event.Emitter]
}

func (c Context) Downgrade() WeakContext {
	return WeakContext{base: c.base.Downgrade(), emitter: weak.Make(c.emitter)}
}

func (w WeakContext) Upgrade() (Context, bool) {
	base, ok := w.base.Upgrade()
	emitter := w.emitter.Value()
	if !ok || emitter == nil {
		return Context{}, false
	}
	return Context{base: base, emitter: emitter}, true
}

func New() Context {
	return Context{base: veynu.New(), emitter: event.New()}
}

func (c Context) Child() (Context, error) {
	base, err := c.base.Child()
	if err != nil {
		return Context{}, err
	}
	return Context{base: base, emitter: c.emitter}, nil
}

func (c Context) Isolate() (Context, error) {
	base, err := c.base.Isolate()
	if err != nil {
		return Context{}, err
	}
	return Context{base: base, emitter: event.New()}, nil
}

func (c Context) Fork() (Context, error) {
	base, err := c.base.Fork()
	if err != nil {
		return Context{}, err
	}
	return Context{base: base, emitter: c.emitter}, nil
}

func (c Context) Extend(source Context) (Context, error) {
	if err := c.base.Extend(source.base); err != nil {
		return Context{}, err
	}
	return c, nil
}

func (c Context) Join(other Context) (Disposable, error) {
	return c.base.Join(other.base)
}

func Action[E any](handler func(E)) Responder[E] { return event.Action(handler) }

func ActionFlow[E any](handler func(E) Flow) Responder[E] { return event.ActionFlow(handler) }

func (c Context) State() State { return c.base.State() }

func (c Context) IsActive() bool { return c.base.IsActive() }

func (c Context) IsDisposed() bool { return c.base.IsDisposed() }

func (c Context) Dispose() error {
	defer runtime.KeepAlive(c)
	return c.base.Dispose()
}

func (c Context) Effect(cleanup func()) (Disposable, error) { return c.base.Effect(cleanup) }

func (c Context) EffectWith(setup func(Disposable) func()) (Disposable, error) {
	defer runtime.KeepAlive(c)
	return c.base.EffectWith(setup)
}

func (c Context) Provide[T any](value T) (Disposable, error) { return c.base.Provide[T](value) }

func (c Context) Get[T any]() (T, bool, error) { return c.base.Get[T]() }

func (c Context) Require[T any]() (T, error) { return c.base.Require[T]() }

func (c Context) Has[T any]() (bool, error) { return c.base.Has[T]() }

func (c Context) On[E any, H interface {
	func(E) | func(E) Flow | Responder[E]
}](handler H) (Disposable, error) {
	if c.emitter == nil {
		return Disposable{}, ErrContextInactive
	}
	return c.emitter.On[E](c.base, handler)
}

func (c Context) Emit[E any](e E) error {
	defer runtime.KeepAlive(c)
	if !c.IsActive() {
		return ErrContextInactive
	}
	c.emitter.Emit[E](e)
	return nil
}
