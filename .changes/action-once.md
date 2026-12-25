---
"veyra": minor:breaking
---

Rename `Action::is_once(&self)` to `Action::once(&self)` in custom implementations and update any calls to the trait method. The `ActionBuilder` method `.once()` is unchanged.
