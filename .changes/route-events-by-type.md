---
"veyra": minor:breaking
---

Register listeners by payload type with `Context::on` and pass payloads to `Context::emit`. Remove manual `impl Event` blocks and calls to `Event::name()`. All `Send + Sync + 'static` types implement `Event` automatically. Service lookup still uses `Service::name()`.
