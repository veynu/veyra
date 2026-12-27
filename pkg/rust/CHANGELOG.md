# Changelog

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
