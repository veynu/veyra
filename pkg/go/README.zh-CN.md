# Veyra Go

Veyra 让 Go 插件通过同一个上下文访问服务、同步收发类型化事件并清理资源。

[English](https://github.com/veynu/veyra/blob/main/pkg/go/README.md) | [简体中文](https://github.com/veynu/veyra/blob/main/pkg/go/README.zh-CN.md) | [项目主页](https://github.com/veynu/veyra/blob/main/README.zh-CN.md) | [Rust](https://github.com/veynu/veyra/blob/main/pkg/rust/README.zh-CN.md)

## 安装

需要 Go 1.27.0 或更高版本。安装 0.3.0 版本时，在你的 Go 模块中运行以下命令。

```sh
go get github.com/veynu/veyra/pkg/go@v0.3.0
```

## 用法

将以下代码保存为 `main.go`。插件从父上下文读取站点名称，只打印第一条达到 12 °C 的读数。

```go
package main

import (
	"fmt"

	"github.com/veynu/veyra/pkg/go"
)

type Station string
type Reading int

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	app, err := veyra.New()
	check(err)
	_, err = app.Provide(Station("North"))
	check(err)
	plugin, err := app.Child()
	check(err)
	station, err := plugin.Require[Station]()
	check(err)
	_, err = plugin.On[Reading](veyra.Action(func(r Reading) {
		fmt.Printf("%s: %d C\n", station, r)
	}).Filter(func(r Reading) bool { return r >= 12 }).Once())
	check(err)

	check(app.Emit(Reading(11)))
	check(app.Emit(Reading(12)))
	check(app.Emit(Reading(13)))
	check(plugin.Dispose())
	station, err = app.Require[Station]()
	check(err)
	fmt.Println(station, "online")
	check(app.Dispose())
}
```

运行 `go run main.go`，预期输出如下。

```text
North: 12 C
North online
```

## 服务与事件

`Provide` 按完整的 Go 类型注册服务。服务缺失时，`Get` 允许查询结果为空，`Require` 则返回错误。`On` 注册监听器并返回 `Disposable`。调用该句柄的 `Dispose` 可提前取消订阅。`Emit` 同步调用匹配的监听器。

使用 `Once()` 时，未通过过滤的事件不会消耗监听机会。每次注册独立生效，在首次匹配时先取消订阅，再调用处理函数。即使并发或递归发出事件，每次注册也最多执行一次。

`On` 也接受 `func(E) veyra.Flow`。返回 `veyra.Stop` 会跳过本次事件的其余监听器。返回 `veyra.Continue` 或使用无返回值的回调会继续分发。用 `veyra.ActionFlow` 设置优先级、过滤条件或单次监听。

## 作用域与生命周期

作用域决定可见性，生命周期决定清理时机。显式调用 `Dispose` 会移除当前上下文的服务注册和监听器，执行 `Effect` 回调，并释放剩余的子上下文。

如果初始化或清理回调尚未结束，`Dispose` 可能返回 `ErrContextBusy`。请在回调外等待其执行完毕，再重试 `Dispose`。

- `Child` 共享服务作用域和事件注册表，生命周期独立。
- `Isolate` 使用独立的服务作用域和事件注册表。
- `Fork` 为本地服务注册创建快照，共享事件注册表。
- `Extend` 导入另一个作用域的本地注册。独立的事件注册表可能发生冲突。
- `Join` 动态关联另一个作用域以查询服务。已有事件总线保持原有绑定。关联独立的事件注册表后，创建子上下文可能失败。

`Downgrade` 创建弱引用。只要还有 `Context` 强引用，`Upgrade` 就能返回支持事件操作的完整 Veyra `Context`。`IsActive` 只反映调用时的状态。

## 许可证

MITNC 1.0 (MIT + NO CLAUDE) — 参见 [LICENSE](https://github.com/veynu/veyra/blob/main/LICENSE)。
