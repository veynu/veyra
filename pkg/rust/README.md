# Veyra Rust

Veyra gives Rust plugins a single context for services, synchronous typed events, and cleanup.

[English](https://github.com/veynu/veyra/blob/main/pkg/rust/README.md) | [简体中文](https://github.com/veynu/veyra/blob/main/pkg/rust/README.zh-CN.md) | [Project home](https://github.com/veynu/veyra/blob/main/README.md) | [Go](https://github.com/veynu/veyra/blob/main/pkg/go/README.md)

## Installation

Requires Rust 1.95 or later. Run this command in your Cargo binary project.

```sh
cargo add veyra
```

## Usage

Save this code in `src/main.rs`. The plugin reads the station name from the parent and prints only the first reading at or above 12 °C.

```rust
use std::sync::Arc;
use veyra::{Context, Event, Service, SmolStr};

struct Station(&'static str);
struct Reading(i32);

impl Service for Station {
    fn name() -> SmolStr {
        "station".into()
    }
}

impl Event for Reading {
    fn name() -> SmolStr {
        "reading".into()
    }
}

fn main() -> veyra::Result<()> {
    let app = Context::new();
    app.provide(Arc::new(Station("North")))?;
    let plugin = app.child()?;
    let station = plugin.require::<Station>()?;
    plugin.on(
        veyra::action(move |r: &Reading| println!("{}: {} C", station.0, r.0))
            .filter(|r: &Reading| r.0 >= 12)
            .once(),
    )?;

    app.emit(&Reading(11))?;
    app.emit(&Reading(12))?;
    app.emit(&Reading(13))?;
    plugin.dispose()?;
    println!("{} online", app.require::<Station>()?.0);
    app.dispose()
}
```

Run `cargo run --quiet`. The expected output is shown below.

```text
North: 12 C
North online
```

## Services and events

`provide` registers a service by its `Service` name. `get` allows a missing service. `require` returns an error if it is missing. The stable name returned by `Event::name` selects the listeners. A listener runs only if the concrete event type also matches. `on` returns a `Disposable`. Call `dispose` on it to unsubscribe early. `emit` calls matching listeners synchronously.

With `once()`, rejected events leave the listener active. Each registration unsubscribes before its handler runs on the first match, so even concurrent or recursive emissions invoke it at most once.

Return `Flow::Stop` from a listener to skip the remaining listeners for the current event. Return `Flow::Continue` or `()` to continue dispatch. Replace `action::<E, _>` with `action::<E, _, _>`. In Rust 2024, closures that only panic may need an explicit `-> ()`.

## Scope and lifetime

Scope determines visibility. Lifetime determines cleanup. Call `dispose` explicitly to remove the context’s registrations and listeners, run `effect` callbacks, and dispose of remaining children.

If `dispose` returns `Error::ContextBusy` because a setup or cleanup callback is still running, wait for it to finish and retry `dispose`. Never wait inside the callback.

- `child` shares the service scope and event emitter with a separate lifetime.
- `isolate` starts with a separate service scope and event emitter.
- `fork` takes a snapshot of local service registrations and shares the event emitter.
- `extend` imports local service registrations from another scope.
- `join` adds a live link for service lookup. Both operations preserve each scope’s event emitter.

`downgrade` creates a weak reference. Even after disposal, `upgrade` returns a `Context` if the original service scope, lifetime, and event emitter are all still alive. `is_active` reports only a snapshot of the current state.

## License

MITNC 1.0 (MIT + NO CLAUDE) — see [LICENSE](https://github.com/veynu/veyra/blob/main/LICENSE).
