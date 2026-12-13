# wayland

Pure-Go Wayland client library for linux/amd64. Standard library only: no CGO. Protocol bindings are generated from the vendored Wayland 1.26.0 and wayland-protocols 1.50 sources.

## Install

Requires Go 1.27 or newer and a running Wayland compositor.

```sh
go get github.com/xogas/wayland
```

## Usage

Connect to the compositor, list the advertised globals, and bind one:

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/xogas/wayland"
)

type registryHandler struct{ globals *[]wayland.Global }

func (h registryHandler) Global(g wayland.Global) { *h.globals = append(*h.globals, g) }
func (h registryHandler) GlobalRemove(uint32)     {}

func main() {
    d, err := wayland.Connect()
    if err != nil {
        panic(err) // set WAYLAND_DISPLAY (with XDG_RUNTIME_DIR) or WAYLAND_SOCKET
    }
    defer d.Close()

    var globals []wayland.Global
    d.GetRegistry(registryHandler{globals: &globals})

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := d.Roundtrip(ctx); err != nil {
        panic(err)
    }

    for _, g := range globals {
        fmt.Println(g.Interface, g.Version)
    }
}
```

Globals are bound through generated helpers or the generic `Registry.Bind`:

```go
compositor, err := wayland.BindCompositor(reg, compositorGlobal)
```

Events are delivered through handlers you pass at bind time; see [examples/](./examples/) for complete programs.

## Generated vs hand-written

The protocol surface is generated; the client runtime is hand-written.

- **Protocol surface** (interfaces, requests, events, enums): generated from the vendored upstream `wayland-protocols/` tree and `cmd/wayland-gen`. Replace the tree or edit the generator, then run `make generate`.
- **Binding shape** (Go names, signatures, handlers, packages): controlled by the hand-written generator. Edit `cmd/wayland-gen`, then run `make generate`.
- **Client runtime** (connection, dispatch, objects, wire format, fd ownership, roundtrip, errors): hand-written. Edit the hand-written root files.
- **Examples, tests**: hand-written. Edit `examples/`, or `*_test.go`.
- **Build, CI, docs**: hand-written. Edit `Makefile`, `.github/`, `README.md`, or `AGENTS.md`.

`wayland_gen.go`, `interfaces_gen.go`, and `protocols/**` are `make generate` output. Never edit them, including their comments. Include the regenerated output in the same change as the generator or XML change.

## License

MIT - see [LICENSE](./LICENSE) for details.
