# Changelog

## [0.7.0]

### Breaking Changes

- [`b7b9793`](https://github.com/veynu/veyra/commit/b7b97934c0a3142cde1ee6d6be51a0d4c892a263) Register listeners by payload type with `Context::on` and pass payloads to `Context::emit`. Remove manual `impl Event` blocks and calls to `Event::name()`. All `Send + Sync + 'static` types implement `Event` automatically. Service lookup still uses `Service::name()`.

## [0.6.0]

### Breaking Changes

- [`3f7e1cd`](https://github.com/veynu/veyra/commit/3f7e1cdc731420f16891099eafb5905d23e79729) Remove `?` from calls to `Context::new()`. In custom `Action` implementations, move any `dispatch` logic into `handle` and return `Flow::Continue` or `Flow::Stop`.
    
    `child` and `fork` share the parent’s event emitter. Use `isolate` for a separate emitter. `join` and `extend` affect services only.
    
    `WeakContext::upgrade` can now succeed after the last handle to the original context is dropped if the service scope, lifetime, and emitter remain alive.

## [0.5.0]

### Breaking Changes

- [`8966228`](https://github.com/veynu/veyra/commit/8966228784b270cacb3c1cc3767eab53785425b5) Update `veynu` and `veynu-event` to 0.6. The re-exported `Disposable` no longer provides `Disposable::is_disposed`. To cancel a registration, call `dispose()` directly.

## [0.4.0]

### Breaking Changes

- [`09f9b13`](https://github.com/veynu/veyra/commit/09f9b134c4b3957b1bae2aee5e18866b754c0781) Return `Flow::Stop` from a listener to skip the remaining listeners for the current event. Replace `action::<E, _>` with `action::<E, _, _>`. In Rust 2024, closures that only panic may need an explicit `-> ()`.

## [0.3.0]

### Breaking Changes

- [`749e596`](https://github.com/veynu/veyra/commit/749e596105ca249df3a8649772753e2e1a5a109c) Rename `Action::is_once(&self)` to `Action::once(&self)` in custom implementations and update any calls to the trait method. The `ActionBuilder` method `.once()` is unchanged.

## [0.2.0]

### New Features

- [`ed71c40`](https://github.com/veynu/veyra/commit/ed71c40489ee87084093295ccf4907951ae62c80) Added one-time listeners that unsubscribe before handling the first matching event, even when events are emitted concurrently or recursively.

## [0.1.0]

### New Features

- [`a997add`](https://github.com/veynu/veyra/commit/a997add57e6d33b3e9ffe7b557622af4a44b50fd) Add a context that combines Veynu services and lifecycle management with typed events, so child contexts can share services and subscribe to events.
