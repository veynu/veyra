use std::{
    fmt,
    sync::{Arc, Weak},
};

pub use veynu::{Disposable, Error, Result, Service, SmolStr, State};
use veynu_event::EventEmitter;
pub use veynu_event::{Action, ActionBuilder, Event, Flow, action};

#[derive(Clone, Default)]
pub struct Context {
    base: veynu::Context,
    emitter: Arc<EventEmitter>,
}

impl PartialEq for Context {
    fn eq(&self, other: &Self) -> bool {
        self.base == other.base
    }
}

impl Eq for Context {}

impl fmt::Debug for Context {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        self.base.fmt(f)
    }
}

#[derive(Clone, Debug)]
pub struct WeakContext {
    base: veynu::WeakContext,
    emitter: Weak<EventEmitter>,
}

impl WeakContext {
    pub fn upgrade(&self) -> Option<Context> {
        Some(Context {
            base: self.base.upgrade()?,
            emitter: self.emitter.upgrade()?,
        })
    }
}

impl Context {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn downgrade(&self) -> WeakContext {
        WeakContext {
            base: self.base.downgrade(),
            emitter: Arc::downgrade(&self.emitter),
        }
    }

    pub fn state(&self) -> State {
        self.base.state()
    }

    pub fn is_active(&self) -> bool {
        self.base.is_active()
    }

    pub fn is_disposed(&self) -> bool {
        self.base.is_disposed()
    }

    pub fn child(&self) -> Result<Self> {
        Ok(Self {
            base: self.base.child()?,
            emitter: Arc::clone(&self.emitter),
        })
    }

    pub fn isolate(&self) -> Result<Self> {
        Ok(Self {
            base: self.base.isolate()?,
            emitter: Arc::default(),
        })
    }

    pub fn extend(&self, source: &Self) -> Result<Self> {
        Ok(Self {
            base: self.base.extend(&source.base)?,
            emitter: Arc::clone(&self.emitter),
        })
    }

    pub fn fork(&self) -> Result<Self> {
        Ok(Self {
            base: self.base.fork()?,
            emitter: Arc::clone(&self.emitter),
        })
    }

    pub fn join(&self, other: &Self) -> Result<Disposable> {
        self.base.join(&other.base)
    }

    pub fn provide<S: Service + ?Sized>(&self, service: Arc<S>) -> Result<Disposable> {
        self.base.provide(service)
    }

    pub fn get<S: Service + ?Sized>(&self) -> Result<Option<Arc<S>>> {
        self.base.get::<S>()
    }

    pub fn has<S: Service + ?Sized>(&self) -> Result<bool> {
        self.base.has::<S>()
    }

    pub fn require<S: Service + ?Sized>(&self) -> Result<Arc<S>> {
        self.base.require::<S>()
    }

    pub fn effect(&self, effect: impl FnOnce() + Send + 'static) -> Result<Disposable> {
        self.base.effect(effect)
    }

    pub fn effect_with<F, D>(&self, setup: F) -> Result<Disposable>
    where
        F: FnOnce(Disposable) -> D,
        D: FnOnce() + Send + 'static,
    {
        self.base.effect_with(setup)
    }

    pub fn dispose(&self) -> Result<()> {
        self.base.dispose()
    }

    pub fn on<E: Event>(&self, action: impl Action<E>) -> Result<Disposable> {
        self.emitter.on(&self.base, action)
    }

    pub fn emit<E: Event>(&self, event: &E) -> Result<()> {
        if !self.base.is_active() {
            return Err(Error::ContextInactive);
        }
        self.emitter.emit(event);
        Ok(())
    }
}
