# Veyra

Veyra gives Rust and Go plugins a single context for services, synchronous typed events, and cleanup.

[English](README.md) | [简体中文](README.zh-CN.md)

Give each plugin a child context. A weather plugin can look up the app’s station service and subscribe to temperature readings. Disposing the child removes its listener while the station remains available to other plugins.

## Guides

Each guide includes the same weather plugin and its expected output.

- [Rust](pkg/rust/README.md) (Rust 1.95+)
- [Go](pkg/go/README.md) (Go 1.27.0+)

## License

MITNC 1.0 (MIT + NO CLAUDE) — see [LICENSE](LICENSE).
