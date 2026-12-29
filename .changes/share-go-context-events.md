---
"veyra-go": minor:breaking
---

Replace `app, err := veyra.New()` and its error check with `app := veyra.New()`. `Child` and `Fork` share the parent’s emitter. Use `Isolate` for separate events. `Join` and `Extend` affect only services.

`WeakContext.Upgrade` can now succeed after you drop the original `Context` wrapper if the base scope, lifetime, and emitter remain reachable. Even a disposed context can remain reachable, so check `IsActive` separately.
