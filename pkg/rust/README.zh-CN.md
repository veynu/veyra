# Veyra Rust

Veyra 让 Rust 插件通过同一个上下文访问服务、同步收发类型化事件并清理资源。

[English](https://github.com/veynu/veyra/blob/main/pkg/rust/README.md) | [简体中文](https://github.com/veynu/veyra/blob/main/pkg/rust/README.zh-CN.md) | [项目主页](https://github.com/veynu/veyra/blob/main/README.zh-CN.md) | [Go](https://github.com/veynu/veyra/blob/main/pkg/go/README.zh-CN.md)

## 安装

需要 Rust 1.95 或更高版本。在你的 Cargo 可执行项目中运行以下命令。

```sh
cargo add veyra
```

## 用法

将以下代码保存为 `src/main.rs`。插件从父上下文读取站点名称，只打印第一条达到 12 °C 的读数。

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
    let app = Context::new();
    app.provide(Arc::new(Station("North")))?;
    let plugin = app.child()?;
    let station = plugin.require::<Station>()?;
    plugin.on(
        veyra::action(move |r: &Reading| println!("{}: {} C", station.0, r.0))
            .filter(|r: &Reading| r.0 >= 12)
            .once(),
    )?;

    app.emit(&Reading(11))?;
    app.emit(&Reading(12))?;
    app.emit(&Reading(13))?;
    plugin.dispose()?;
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

`provide` 按 `Service` 名称注册服务。服务缺失时，`get` 允许查询结果为空，`require` 则返回错误。`Event::name` 返回的稳定名称用于选择监听器。只有具体事件类型也匹配时，监听器才会执行。`on` 注册监听器并返回 `Disposable`。调用该句柄的 `dispose` 可提前取消订阅。`emit` 同步调用匹配的监听器。

使用 `once()` 时，未通过过滤的事件不会消耗监听机会。每次注册独立生效，在首次匹配时先取消订阅，再调用处理函数。即使并发或递归发出事件，每次注册也最多执行一次。

监听器返回 `veyra::Flow::Stop` 会跳过本次事件的其余监听器。返回 `veyra::Flow::Continue` 或 `()` 会继续分发。将 `action::<E, _>` 改为 `action::<E, _, _>`。在 Rust 2024 中，只调用 `panic!` 的闭包可能需要显式标注 `-> ()`。

## 作用域与生命周期

作用域决定可见性，生命周期决定清理时机。显式调用 `dispose` 会移除当前上下文的服务注册和监听器，执行 `effect` 回调，并释放剩余的子上下文。

如果初始化或清理回调尚未结束，`dispose` 可能返回 `Error::ContextBusy`。请在回调外等待其执行完毕，再重试 `dispose`。

- `child` 共享服务作用域和事件发射器，生命周期独立。
- `isolate` 使用独立的服务作用域和事件发射器。
- `fork` 为本地服务注册创建快照，共享事件发射器。
- `extend` 导入另一个作用域的本地服务注册。
- `join` 动态关联另一个作用域以查询服务。两种操作都保留各自的事件发射器。

`downgrade` 创建弱引用。即使已调用 `dispose`，只要原有的服务作用域、生命周期对象和事件发射器都还存在，`upgrade` 就能返回 `Context`。`is_active` 只反映调用时的状态。

## 许可证

MITNC 1.0 (MIT + NO CLAUDE) — 参见 [LICENSE](https://github.com/veynu/veyra/blob/main/LICENSE)。
