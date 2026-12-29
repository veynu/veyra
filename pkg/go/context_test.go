package veyra_test

import (
	"errors"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/veynu/veyra/pkg/go"
)

func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func root(t *testing.T) veyra.Context {
	t.Helper()
	c := veyra.New()
	t.Cleanup(func() { check(t, c.Dispose()) })
	return c
}

func TestScopes(t *testing.T) {
	c := root(t)
	d, e := c.Provide(42)
	check(t, e)
	if _, e := c.Provide(7); !errors.Is(e, veyra.ErrDuplicateService) {
		t.Fatal(e)
	}
	child, e := c.Child()
	check(t, e)
	f, e := c.Fork()
	check(t, e)
	i, e := c.Isolate()
	check(t, e)
	if _, e := i.Require[int](); !errors.Is(e, veyra.ErrMissingService) {
		t.Fatal(e)
	}
	_, e = c.Provide("late")
	check(t, e)
	if v, e := child.Require[string](); e != nil || v != "late" {
		t.Fatal(v, e)
	}
	if ok, e := f.Has[string](); ok || e != nil {
		t.Fatal(ok, e)
	}
	if v, ok, e := f.Get[int](); !ok || v != 42 || e != nil {
		t.Fatal(v, ok, e)
	}
	x, e := f.Extend(c)
	check(t, e)
	if v, e := x.Require[string](); x != f || v != "late" || e != nil {
		t.Fatal(v, e)
	}
	check(t, d.Dispose())
	if ok, e := f.Has[int](); ok || e != nil {
		t.Fatal(ok, e)
	}
	check(t, c.Dispose())
	if !child.IsDisposed() || !f.IsDisposed() || !i.IsDisposed() {
		t.Fatal("derived lifetime still active")
	}
}

func TestIndependentEmitters(t *testing.T) {
	c, b := root(t), root(t)
	_, e := b.Provide(42)
	check(t, e)
	var got []int
	_, e = c.On[int](func(n int) { got = append(got, n) })
	check(t, e)
	_, e = b.On[int](func(n int) { got = append(got, -n) })
	check(t, e)
	link, e := c.Join(b)
	check(t, e)
	if v, e := c.Require[int](); v != 42 || e != nil {
		t.Fatal(v, e)
	}
	child, e := c.Child()
	check(t, e)
	check(t, child.Emit(1))
	check(t, link.Dispose())
	if ok, e := c.Has[int](); ok || e != nil {
		t.Fatal(ok, e)
	}
	x, e := c.Extend(b)
	check(t, e)
	if v, e := x.Require[int](); v != 42 || e != nil {
		t.Fatal(v, e)
	}
	check(t, x.Emit(2))
	check(t, b.Emit(3))
	if !slices.Equal(got, []int{1, 2, -3}) {
		t.Fatal(got)
	}
}

func TestEvents(t *testing.T) {
	c := root(t)
	child, e := c.Child()
	check(t, e)
	f, e := c.Fork()
	check(t, e)
	i, e := c.Isolate()
	check(t, e)
	var got []int
	_, e = c.On[int](func(n int) { got = append(got, n) })
	check(t, e)
	even := veyra.Action(func(n int) { got = append(got, -n) }).
		Priority(2).
		Filter(func(n int) bool { return n%2 == 0 })
	_, e = child.On[int](even)
	check(t, e)
	check(t, i.Emit(4))
	check(t, f.Emit(2))
	check(t, c.Emit(3))
	check(t, child.Dispose())
	if _, e := child.On[int](even); !errors.Is(e, veyra.ErrContextInactive) {
		t.Fatal(e)
	}
	if e := child.Emit(4); !errors.Is(e, veyra.ErrContextInactive) {
		t.Fatal(e)
	}
	check(t, c.Emit(4))
	if !slices.Equal(got, []int{-2, 2, 3, 4}) {
		t.Fatal(got)
	}
}

func TestWeakAndEffects(t *testing.T) {
	c := root(t)
	w := c.Downgrade()
	var calls int
	_, e := c.On[int](func(n int) { calls += n })
	check(t, e)
	u, ok := w.Upgrade()
	if !ok || u != c {
		t.Fatal("lost context")
	}
	check(t, u.Emit(3))
	_, e = c.Effect(func() { calls++ })
	check(t, e)
	d, e := c.EffectWith(func(veyra.Disposable) func() { return func() { calls += 2 } })
	check(t, e)
	check(t, c.Dispose())
	u, ok = w.Upgrade()
	if !ok || u != c || u.State() != veyra.Disposed || calls != 6 || !d.IsDisposed() {
		t.Fatal(ok, u.State(), calls)
	}
	if e := u.Emit(1); !errors.Is(e, veyra.ErrContextInactive) {
		t.Fatal(e)
	}
}

func TestWeakDoesNotRetain(t *testing.T) {
	w := func() veyra.WeakContext {
		c := veyra.New()
		return c.Downgrade()
	}()
	for range 10 {
		runtime.GC()
		if _, ok := w.Upgrade(); !ok {
			return
		}
	}
	t.Fatal("context still reachable")
}

func TestZero(t *testing.T) {
	var c veyra.Context
	if c.IsActive() || !c.IsDisposed() {
		t.Fatal(c.State())
	}
	if _, ok := c.Downgrade().Upgrade(); ok {
		t.Fatal("zero upgraded")
	}
	if _, e := c.Child(); !errors.Is(e, veyra.ErrContextInactive) {
		t.Fatal(e)
	}
	if _, e := c.On[int](func(int) {}); !errors.Is(e, veyra.ErrContextInactive) {
		t.Fatal(e)
	}
	if e := c.Emit(1); !errors.Is(e, veyra.ErrContextInactive) {
		t.Fatal(e)
	}
	if _, ok, e := c.Get[int](); ok || e != nil {
		t.Fatal(ok, e)
	}
	check(t, c.Dispose())
}

func TestConcurrentEmit(t *testing.T) {
	c := root(t)
	var count atomic.Int64
	_, e := c.On[int](func(int) { count.Add(1) })
	check(t, e)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				if e := c.Emit(1); e != nil {
					t.Error(e)
					return
				}
			}
		})
	}
	wg.Wait()
	if count.Load() != 800 {
		t.Fatal(count.Load())
	}
}

func assertReachable(t *testing.T, w veyra.WeakContext) {
	t.Helper()
	runtime.GC()
	if _, ok := w.Upgrade(); !ok {
		t.Error("context collected during callback")
	}
}

func TestCallbackLifetime(t *testing.T) {
	t.Run("Emit", func(t *testing.T) {
		c := veyra.New()
		w := c.Downgrade()
		_, err := c.On[int](func(int) { assertReachable(t, w) })
		check(t, err)
		check(t, c.Emit(1))
	})
	t.Run("EffectWith", func(t *testing.T) {
		c := veyra.New()
		w := c.Downgrade()
		_, err := c.EffectWith(func(veyra.Disposable) func() {
			assertReachable(t, w)
			return func() {}
		})
		check(t, err)
	})
	t.Run("Dispose", func(t *testing.T) {
		c := veyra.New()
		w := c.Downgrade()
		_, err := c.Effect(func() { assertReachable(t, w) })
		check(t, err)
		check(t, c.Dispose())
	})
}

func TestDisposeDuringSetup(t *testing.T) {
	c := veyra.New()
	cleaned := 0
	_, err := c.EffectWith(func(veyra.Disposable) func() {
		if err := c.Dispose(); !errors.Is(err, veyra.ErrContextBusy) {
			t.Fatalf("dispose during setup: %v", err)
		}
		if c.State() != veyra.Disposing {
			t.Fatal(c.State())
		}
		return func() { cleaned++ }
	})
	check(t, err)
	check(t, c.Dispose())
	if !c.IsDisposed() || cleaned != 1 {
		t.Fatal(c.State(), cleaned)
	}
}

func TestOnceDisposesBeforeFirstMatchingHandler(t *testing.T) {
	c := root(t)
	var subscription veyra.Disposable
	calls := 0
	listener := veyra.Action(func(n int) {
		calls++
		if !subscription.IsDisposed() || calls != 1 {
			t.Fatal("once listener still active or called twice")
		}
		check(t, c.Emit(n))
	}).Filter(func(n int) bool { return n > 0 }).Once()
	var err error
	subscription, err = c.On[int](listener)
	check(t, err)
	check(t, c.Emit(0))
	if subscription.IsDisposed() {
		t.Fatal("rejected event consumed listener")
	}
	check(t, c.Emit(1))
	if calls != 1 {
		t.Fatal(calls)
	}
	check(t, c.Emit(2))
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestConcurrentOnceRegistrationsAreIndependent(t *testing.T) {
	c := root(t)
	var calls [2]atomic.Int32
	for i := range calls {
		_, err := c.On[int](veyra.Action(func(int) { calls[i].Add(1) }).Once())
		check(t, err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			<-start
			if err := c.Emit(1); err != nil {
				t.Error(err)
			}
		})
	}
	close(start)
	wg.Wait()
	for i := range calls {
		if calls[i].Load() != 1 {
			t.Fatal(i, calls[i].Load())
		}
	}
}
