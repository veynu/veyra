# Veyra

Veyra 让 Rust 和 Go 插件通过同一个上下文访问服务、同步收发类型化事件并清理资源。

[English](README.md) | [简体中文](README.zh-CN.md)

为每个插件创建一个子上下文。例如，天气插件可以查询应用提供的气象站服务并订阅温度读数。释放子上下文后，插件的监听器随之移除，其他插件仍可使用气象站服务。

## 使用指南

两份指南都包含同一个天气插件示例及其预期输出。

- [Rust](pkg/rust/README.zh-CN.md) (Rust 1.95+)
- [Go](pkg/go/README.zh-CN.md) (Go 1.27.0+)

## 许可证

MITNC 1.0 (MIT + NO CLAUDE) — 参见 [LICENSE](LICENSE)。
