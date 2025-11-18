# goDOM

**goDOM** is a lightweight, React-like library for building frontend applications using Go and WebAssembly. It provides a familiar component-based architecture and virtual DOM rendering for Go developers.

## Features

- ⚛️ **React-like API**: Use `godom.H` to create virtual DOM nodes.
- 🚀 **WebAssembly**: Compiles to WASM for high-performance web applications.
- 🛠️ **CLI Tool**: Built-in scaffolding tool to jumpstart your projects.
- 📦 **Zero Dependencies**: (Almost) zero external dependencies, relying on standard `syscall/js`.

## Installation

```bash
go get github.com/aasm3535/godom
```

## Quick Start

### Using the CLI

1.  Install the CLI tool (optional but recommended):
    ```bash
    go install github.com/aasm3535/godom/cmd/godom@latest
    ```

2.  Create a new project:
    ```bash
    godom create my-app
    cd my-app
    ```

3.  Build and run:
    *Note: You need `wasm_exec.js` from your Go installation in the project directory.*
    ```bash
    GOOS=js GOARCH=wasm go build -o main.wasm main.go
    # Serve the directory with a web server (e.g., python -m http.server)
    ```

### Manual Setup

```go
package main

import (
	"github.com/aasm3535/godom/godom"
)

func main() {
	c := make(chan struct{}, 0)

	render := func() {
		vnode := godom.H("div", nil,
			godom.H("h1", nil, "Hello World"),
		)
		godom.Render(vnode, "app")
	}

	render()
	<-c
}
```

## API Reference

### `godom.H(tag string, props map[string]interface{}, children ...interface{})`
Creates a new Virtual DOM node.
- `tag`: HTML tag name (e.g., "div", "span").
- `props`: Map of attributes and event listeners.
- `children`: Child nodes (VNodes or strings).

### `godom.Render(vnode VNode, containerID string)`
Renders the virtual DOM into the specified container element.

## License

MIT
