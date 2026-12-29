# Veyra Go

Veyra 让 Go 插件通过同一个上下文访问服务、同步收发类型化事件并清理资源。

[English](https://github.com/veynu/veyra/blob/main/pkg/go/README.md) | [简体中文](https://github.com/veynu/veyra/blob/main/pkg/go/README.zh-CN.md) | [项目主页](https://github.com/veynu/veyra/blob/main/README.zh-CN.md) | [Rust](https://github.com/veynu/veyra/blob/main/pkg/rust/README.zh-CN.md)

## 安装

需要 Go 1.27.0 或更高版本。在你的 Go 模块中运行以下命令。

```sh
go get github.com/veynu/veyra/pkg/go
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
	app := veyra.New()
	_, err := app.Provide(Station("North"))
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

`Provide` 按完整的 Go 类型注册服务。服务缺失时，`Get` 允许查询结果为空，`Require` 则返回错误。`On` 注册监听器并返回 `Disposable`。调用该句柄的 `Dispose` 可提前取消订阅。`Emit` 同步调用匹配的监听器。上下文失效后，`On` 和 `Emit` 都返回 `veyra.ErrContextInactive`。

使用 `Once()` 时，未通过过滤的事件不会消耗监听机会。每次注册独立生效，在首次匹配时先取消订阅，再调用处理函数。即使并发或递归发出事件，每次注册也最多执行一次。

`On` 也接受 `func(E) veyra.Flow`。返回 `veyra.Stop` 会跳过本次事件的其余监听器。返回 `veyra.Continue` 或使用无返回值的回调会继续分发。用 `veyra.ActionFlow` 设置优先级、过滤条件或单次监听。

## 作用域与生命周期

作用域决定可见性，生命周期决定清理时机。显式调用 `Dispose` 会移除当前上下文的服务注册和监听器，执行 `Effect` 回调，并释放剩余的子上下文。

如果初始化或清理回调尚未结束，`Dispose` 可能返回 `ErrContextBusy`。请在回调外等待其执行完毕，再重试 `Dispose`。

- `Child` 共享服务作用域和事件发射器，生命周期独立。
- `Isolate` 使用独立的服务作用域和事件发射器。
- `Fork` 为本地服务注册创建快照，共享事件发射器。
- `Extend` 只导入另一个作用域的本地服务注册。
- `Join` 只为服务查询建立动态关联。两种操作都不会改变事件发射器。

请保留持有订阅的上下文。`Downgrade` 创建弱引用。只有底层作用域、生命周期和事件发射器都仍然存在时，`Upgrade` 才能成功。已释放的上下文也可能升级成功。用 `IsActive` 查询当前状态。

## 许可证

MITNC 1.0 (MIT + NO CLAUDE) — 参见 [LICENSE](https://github.com/veynu/veyra/blob/main/LICENSE)。
