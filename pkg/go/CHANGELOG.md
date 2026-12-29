# Changelog

## [0.4.0]

### Breaking Changes

- [`3f7e1cd`](https://github.com/veynu/veyra/commit/3f7e1cdc731420f16891099eafb5905d23e79729) Replace `app, err := veyra.New()` and its error check with `app := veyra.New()`. `Child` and `Fork` share the parent’s emitter. Use `Isolate` for separate events. `Join` and `Extend` affect only services.
    
    `WeakContext.Upgrade` can now succeed after you drop the original `Context` wrapper if the base scope, lifetime, and emitter remain reachable. Even a disposed context can remain reachable, so check `IsActive` separately.

## [0.3.0]

### New Features

- [`09f9b13`](https://github.com/veynu/veyra/commit/09f9b134c4b3957b1bae2aee5e18866b754c0781) Return `Stop` from a `func(E) Flow` listener to skip remaining listeners for the current event. Use `ActionFlow` to set priority, filter events, or listen once.

## [0.2.0]

### New Features

- [`ed71c40`](https://github.com/veynu/veyra/commit/ed71c40489ee87084093295ccf4907951ae62c80) Added one-time listeners that unsubscribe before handling the first matching event, even when events are emitted concurrently or recursively.

## [0.1.0]

### New Features

- [`a997add`](https://github.com/veynu/veyra/commit/a997add57e6d33b3e9ffe7b557622af4a44b50fd) Add a context that combines Veynu services and lifecycle management with typed events, so child contexts can share services and subscribe to events.
