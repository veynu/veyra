use std::sync::{
    Arc, Mutex,
    atomic::{AtomicUsize, Ordering::Relaxed},
};
use veyra::{Context, Error, Event, Result, Service, SmolStr, State, action};

struct Value(u32);

impl Service for Value {
    fn name() -> SmolStr {
        "value".into()
    }
}

struct Tick(u32);

impl Event for Tick {
    fn name() -> SmolStr {
        "tick".into()
    }
}

#[test]
fn services_and_snapshots() -> Result<()> {
    let root = Context::new()?;
    let child = root.child()?;
    let isolated = root.isolate()?;
    let early = root.fork()?;
    assert!(
        matches!(root.require::<Value>(), Err(Error::MissingService { name }) if name == "value")
    );
    let registration = child.provide(Arc::new(Value(7)))?;
    assert!(
        matches!(root.provide(Arc::new(Value(8))), Err(Error::DuplicateService(name)) if name == "value")
    );
    let late = root.fork()?;
    assert_eq!(late.require::<Value>()?.0, 7);
    assert!(!early.has::<Value>()? && !isolated.has::<Value>()?);
    assert_eq!(early.extend(&root)?.require::<Value>()?.0, 7);
    child.dispose()?;
    assert!(registration.is_disposed());
    for scope in [&root, &early, &late] {
        assert!(scope.get::<Value>()?.is_none());
    }
    root.dispose()?;
    assert!(isolated.is_disposed() && early.is_disposed() && late.is_disposed());
    Ok(())
}

#[test]
fn independent_registries_conflict_and_unlink_recovers() -> Result<()> {
    let root = Context::new()?;
    let other = Context::new()?;
    other.provide(Arc::new(Value(9)))?;
    assert!(
        matches!(root.extend(&other), Err(Error::DuplicateService(name)) if name == "veynu.event")
    );
    assert!(!root.has::<Value>()?);
    let link = root.join(&other)?;
    assert_eq!(root.require::<Value>()?.0, 9);
    for _ in 0..8 {
        assert!(
            matches!(root.child(), Err(Error::DuplicateService(name)) if name == "veynu.event")
        );
    }
    link.dispose()?;
    assert!(!root.has::<Value>()?);
    let child = root.child()?;
    root.dispose()?;
    assert!(child.is_disposed() && other.is_active());
    Ok(())
}

#[test]
fn weak_upgrade_preserves_original_bus() -> Result<()> {
    let ctx = Context::new()?;
    let weak = ctx.downgrade();
    let hits = Arc::new(AtomicUsize::new(0));
    let seen = hits.clone();
    let callback = weak.clone();
    ctx.on(move |_: &Tick| {
        assert!(callback.upgrade().unwrap().is_active());
        seen.fetch_add(1, Relaxed);
    })?;
    let other = Context::new()?;
    let _link = ctx.join(&other)?;
    let upgraded = weak.upgrade().unwrap();
    drop(ctx);
    upgraded.emit(&Tick(0))?;
    assert_eq!(hits.load(Relaxed), 1);
    upgraded.dispose()?;
    assert_eq!(weak.upgrade().unwrap().state(), State::Disposed);
    assert!(matches!(
        upgraded.emit(&Tick(0)),
        Err(Error::ContextInactive)
    ));
    assert!(matches!(upgraded.child(), Err(Error::ContextInactive)));
    drop(upgraded);
    assert!(weak.upgrade().is_none());
    let expired = Context::new()?.downgrade();
    assert!(expired.upgrade().is_none());
    Ok(())
}

#[test]
fn scoped_filters_and_priority() -> Result<()> {
    let ctx = Context::new()?;
    let child = ctx.child()?;
    let log = Arc::new(Mutex::new(Vec::new()));
    for (priority, label) in [(0, "low"), (2, "first"), (2, "second")] {
        let log = log.clone();
        let listener = action(move |_: &Tick| log.lock().unwrap().push(label))
            .priority(priority)
            .filter(|tick: &Tick| tick.0 > 0);
        child.on(listener)?;
    }
    ctx.emit(&Tick(0))?;
    ctx.isolate()?.emit(&Tick(1))?;
    ctx.fork()?.emit(&Tick(1))?;
    child.dispose()?;
    ctx.emit(&Tick(1))?;
    assert_eq!(*log.lock().unwrap(), ["first", "second", "low"]);
    Ok(())
}

#[test]
fn dispose_during_setup_cleans_up_before_retry() -> Result<()> {
    let ctx = Context::new()?;
    let weak = ctx.downgrade();
    let callback = weak.clone();
    let calls = Arc::new(AtomicUsize::new(0));
    let cleaned = calls.clone();
    let effect = ctx.effect_with(|_| {
        assert!(matches!(ctx.dispose(), Err(Error::ContextBusy)));
        assert_eq!(ctx.state(), State::Disposing);
        move || {
            assert_eq!(callback.upgrade().unwrap().state(), State::Disposing);
            cleaned.fetch_add(1, Relaxed);
        }
    })?;
    assert!(effect.is_disposed());
    assert_eq!(calls.load(Relaxed), 1);
    ctx.dispose()?;
    assert!(ctx.is_disposed());
    assert_eq!(calls.load(Relaxed), 1);
    drop(ctx);
    assert!(weak.upgrade().is_none());
    Ok(())
}

#[test]
fn concurrent_emission_and_cleanup() -> Result<()> {
    let ctx = Context::new()?;
    let hits = Arc::new(AtomicUsize::new(0));
    let seen = hits.clone();
    let subscription = ctx.on(move |_: &Tick| {
        seen.fetch_add(1, Relaxed);
    })?;
    std::thread::scope(|scope| {
        for _ in 0..8 {
            scope.spawn(|| ctx.emit(&Tick(1)).unwrap());
        }
    });
    subscription.dispose()?;
    ctx.emit(&Tick(1))?;
    assert_eq!(hits.load(Relaxed), 8);
    let cleaned = hits.clone();
    let effect = ctx.effect_with(|handle| {
        assert!(!handle.is_disposed());
        move || {
            cleaned.fetch_add(1, Relaxed);
        }
    })?;
    let cleaned = hits.clone();
    ctx.effect(move || {
        cleaned.fetch_add(1, Relaxed);
    })?;
    effect.dispose()?;
    ctx.dispose()?;
    ctx.dispose()?;
    assert_eq!(hits.load(Relaxed), 10);
    Ok(())
}

#[test]
fn once_disposes_before_first_matching_handler() -> Result<()> {
    let ctx = Context::new()?;
    let handle = Arc::new(std::sync::OnceLock::<veyra::Disposable>::new());
    let calls = Arc::new(AtomicUsize::new(0));
    let listener = {
        let handle = handle.clone();
        let calls = calls.clone();
        let ctx = ctx.clone();
        action(move |tick: &Tick| {
            assert!(handle.get().unwrap().is_disposed());
            assert_eq!(calls.fetch_add(1, Relaxed), 0);
            ctx.emit(tick).unwrap();
        })
        .filter(|tick: &Tick| tick.0 > 0)
        .once()
    };
    let subscription = handle.get_or_init(|| ctx.on(listener).unwrap());
    ctx.emit(&Tick(0))?;
    assert!(!subscription.is_disposed());
    ctx.emit(&Tick(1))?;
    assert_eq!(calls.load(Relaxed), 1);
    ctx.emit(&Tick(2))?;
    assert_eq!(calls.load(Relaxed), 1);
    ctx.dispose()
}

#[test]
fn concurrent_once_registrations_are_independent() -> Result<()> {
    let ctx = Context::new()?;
    let calls = [Arc::new(AtomicUsize::new(0)), Arc::new(AtomicUsize::new(0))];
    for count in &calls {
        let count = count.clone();
        ctx.on(action(move |_: &Tick| {
            count.fetch_add(1, Relaxed);
        })
        .once())?;
    }
    let start = std::sync::Barrier::new(8);
    std::thread::scope(|scope| {
        for _ in 0..8 {
            scope.spawn(|| {
                start.wait();
                ctx.emit(&Tick(1)).unwrap();
            });
        }
    });
    for count in calls {
        assert_eq!(count.load(Relaxed), 1);
    }
    ctx.dispose()
}
