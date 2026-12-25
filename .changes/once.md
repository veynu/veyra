---
"veyra": minor:feat
"veyra-go": minor:feat
---

Added one-time listeners that unsubscribe before handling the first matching event, even when events are emitted concurrently or recursively.
