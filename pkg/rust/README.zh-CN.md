# Veyra Rust

Veyra 让 Rust 插件通过同一个上下文访问服务、同步收发类型化事件并清理资源。

[English](https://github.com/veynu/veyra/blob/main/pkg/rust/README.md) | [简体中文](https://github.com/veynu/veyra/blob/main/pkg/rust/README.zh-CN.md) | [项目主页](https://github.com/veynu/veyra/blob/main/README.zh-CN.md) | [Go](https://github.com/veynu/veyra/blob/main/pkg/go/README.zh-CN.md)

## 安装

需要 Rust 1.95 或更高版本。安装 0.1.0 版本时，在你的 Cargo 可执行项目中运行以下命令。

```sh
cargo add veyra@0.1.0
```

## 用法

将以下代码保存到 `src/main.rs`。插件从父上下文获取气象站名称，打印第一次读数。释放子上下文后，第二次读数无人监听，父上下文仍能查询气象站。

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
    let app = Context::new()?;
    app.provide(Arc::new(Station("North")))?;
    let plugin = app.child()?;
    let station = plugin.require::<Station>()?;
    plugin.on(move |r: &Reading| println!("{}: {} C", station.0, r.0))?;

    app.emit(&Reading(12))?;
    plugin.dispose()?;
    app.emit(&Reading(13))?;
    println!("{} online", app.require::<Station>()?.0);
    app.dispose()
}
```

运行 `cargo run --quiet`，预期输出如下。

```text
North: 12 C
North online
```

## 服务与事件

`provide` 按 `Service` 名称注册服务。服务缺失时，`get` 允许查询结果为空，`require` 则返回错误。`on` 注册监听器并返回 `Disposable`。调用该句柄的 `dispose` 可提前取消订阅。`emit` 同步调用匹配的监听器。

## 作用域与生命周期

作用域决定可见性，生命周期决定清理时机。显式调用 `dispose` 会移除当前上下文的服务注册和监听器，执行 `effect` 回调，并释放剩余的子上下文。

如果初始化或清理回调尚未结束，`dispose` 可能返回 `Error::ContextBusy`。请在回调外等待其执行完毕，再重试 `dispose`。

- `child` 共享服务作用域和事件注册表，生命周期独立。
- `isolate` 使用独立的服务作用域和事件注册表。
- `fork` 为本地服务注册创建快照，共享事件注册表。
- `extend` 导入另一个作用域的本地注册。独立的事件注册表可能发生冲突。
- `join` 动态关联另一个作用域以查询服务。已有事件总线保持原有绑定。关联独立的事件注册表后，创建子上下文可能失败。

`downgrade` 创建弱引用。只要还有 `Context` 强引用，`upgrade` 就能返回支持事件操作的完整 Veyra `Context`。`is_active` 只反映调用时的状态。

## 许可证

MITNC 1.0 (MIT + NO CLAUDE) — 参见 [LICENSE](https://github.com/veynu/veyra/blob/main/LICENSE)。
