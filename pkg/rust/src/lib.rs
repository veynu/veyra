use std::sync::{Arc, Weak};

pub use veynu::{Disposable, Error, Result, Service, SmolStr, State};
use veynu_event::EventBus;
pub use veynu_event::{Action, ActionBuilder, Event, Flow, action};

#[derive(Clone)]
pub struct Context {
    inner: Arc<Inner>,
}

struct Inner {
    base: veynu::Context,
    bus: EventBus,
}

#[derive(Clone, Debug)]
pub struct WeakContext {
    inner: Weak<Inner>,
}

impl WeakContext {
    pub fn upgrade(&self) -> Option<Context> {
        self.inner.upgrade().map(|inner| Context { inner })
    }
}

impl Context {
    pub fn new() -> Result<Self> {
        let base = veynu::Context::new();
        let bus = EventBus::new(&base)?;
        Ok(Self {
            inner: Arc::new(Inner { base, bus }),
        })
    }

    pub fn downgrade(&self) -> WeakContext {
        WeakContext {
            inner: Arc::downgrade(&self.inner),
        }
    }

    pub fn state(&self) -> State {
        self.inner.base.state()
    }

    pub fn is_active(&self) -> bool {
        self.inner.base.is_active()
    }

    pub fn is_disposed(&self) -> bool {
        self.inner.base.is_disposed()
    }

    pub fn child(&self) -> Result<Self> {
        let base = self.inner.base.child()?;
        let bus = EventBus::new(&base).inspect_err(|_| {
            let _ = base.dispose();
        })?;
        Ok(Self {
            inner: Arc::new(Inner { base, bus }),
        })
    }

    pub fn isolate(&self) -> Result<Self> {
        let base = self.inner.base.isolate()?;
        let bus = EventBus::new(&base).inspect_err(|_| {
            let _ = base.dispose();
        })?;
        Ok(Self {
            inner: Arc::new(Inner { base, bus }),
        })
    }

    pub fn extend(&self, source: &Self) -> Result<Self> {
        self.inner.base.extend(&source.inner.base)?;
        Ok(self.clone())
    }

    pub fn fork(&self) -> Result<Self> {
        let base = self.inner.base.fork()?;
        let bus = EventBus::new(&base).inspect_err(|_| {
            let _ = base.dispose();
        })?;
        Ok(Self {
            inner: Arc::new(Inner { base, bus }),
        })
    }

    pub fn join(&self, other: &Self) -> Result<Disposable> {
        self.inner.base.join(&other.inner.base)
    }

    pub fn provide<S: Service + ?Sized>(&self, service: Arc<S>) -> Result<Disposable> {
        self.inner.base.provide(service)
    }

    pub fn get<S: Service + ?Sized>(&self) -> Result<Option<Arc<S>>> {
        self.inner.base.get::<S>()
    }

    pub fn has<S: Service + ?Sized>(&self) -> Result<bool> {
        self.inner.base.has::<S>()
    }

    pub fn require<S: Service + ?Sized>(&self) -> Result<Arc<S>> {
        self.inner.base.require::<S>()
    }

    pub fn effect(&self, effect: impl FnOnce() + Send + 'static) -> Result<Disposable> {
        self.inner.base.effect(effect)
    }

    pub fn effect_with<F, D>(&self, setup: F) -> Result<Disposable>
    where
        F: FnOnce(Disposable) -> D,
        D: FnOnce() + Send + 'static,
    {
        self.inner.base.effect_with(setup)
    }

    pub fn dispose(&self) -> Result<()> {
        self.inner.base.dispose()
    }

    pub fn on<E: Event>(&self, action: impl Action<E>) -> Result<Disposable> {
        self.inner.bus.on(action)
    }

    pub fn emit<E: Event>(&self, event: &E) -> Result<()> {
        self.inner.bus.emit(event)
    }
}
