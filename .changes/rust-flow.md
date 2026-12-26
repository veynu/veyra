---
"veyra": minor:breaking
---

Return `Flow::Stop` from a listener to skip the remaining listeners for the current event. Replace `action::<E, _>` with `action::<E, _, _>`. In Rust 2024, closures that only panic may need an explicit `-> ()`.
