---
"veyra": minor:breaking
---

Update `veynu` and `veynu-event` to 0.6. The re-exported `Disposable` no longer provides `Disposable::is_disposed`. To cancel a registration, call `dispose()` directly.
