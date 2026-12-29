# Veyra Go

Veyra gives Go plugins a single context for services, synchronous typed events, and cleanup.

[English](https://github.com/veynu/veyra/blob/main/pkg/go/README.md) | [简体中文](https://github.com/veynu/veyra/blob/main/pkg/go/README.zh-CN.md) | [Project home](https://github.com/veynu/veyra/blob/main/README.md) | [Rust](https://github.com/veynu/veyra/blob/main/pkg/rust/README.md)

## Installation

Requires Go 1.27.0 or later. Run this command in your Go module.

```sh
go get github.com/veynu/veyra/pkg/go
```

## Usage

Save this code in `main.go`. The plugin reads the station name from the parent and prints only the first reading at or above 12 °C.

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

Run `go run main.go`. The expected output is shown below.

```text
North: 12 C
North online
```

## Services and events

`Provide` registers a service by its exact Go type. `Get` allows a missing service. `Require` returns an error if it is missing. `On` returns a `Disposable`. Call `Dispose` on it to unsubscribe early. `Emit` calls matching listeners synchronously. Both `On` and `Emit` return `veyra.ErrContextInactive` on an inactive context.

With `Once()`, rejected events leave the listener active. Each registration unsubscribes before its handler runs on the first match, so even concurrent or recursive emissions invoke it at most once.

`On` also accepts `func(E) veyra.Flow`. Returning `veyra.Stop` skips the remaining listeners for this event. Returning `veyra.Continue` or using a callback without a return value continues dispatch. Use `veyra.ActionFlow` to set priority, filter events, or listen once.

## Scope and lifetime

Scope determines visibility. Lifetime determines cleanup. Call `Dispose` explicitly to remove the context’s registrations and listeners, run `Effect` callbacks, and dispose of remaining children.

If `Dispose` returns `ErrContextBusy` because a setup or cleanup callback is still running, wait for it to finish and retry `Dispose`. Never wait inside the callback.

- `Child` shares the service scope and event emitter with a separate lifetime.
- `Isolate` starts with a separate service scope and event emitter.
- `Fork` takes a snapshot of local service registrations and shares the event emitter.
- `Extend` imports only local service registrations from another scope.
- `Join` adds a live link for service lookup. Both operations leave the emitter unchanged.

Keep the contexts that own subscriptions alive. `Downgrade` creates a weak reference. `Upgrade` succeeds only while the underlying scope, lifetime, and emitter are all still available. It can succeed even after disposal. Use `IsActive` to check the current state.

## License

MITNC 1.0 (MIT + NO CLAUDE) — see [LICENSE](https://github.com/veynu/veyra/blob/main/LICENSE).
