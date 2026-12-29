---
"veyra": minor:breaking
---

Remove `?` from calls to `Context::new()`. In custom `Action` implementations, move any `dispatch` logic into `handle` and return `Flow::Continue` or `Flow::Stop`.

`child` and `fork` share the parent’s event emitter. Use `isolate` for a separate emitter. `join` and `extend` affect services only.

`WeakContext::upgrade` can now succeed after the last handle to the original context is dropped if the service scope, lifetime, and emitter remain alive.
