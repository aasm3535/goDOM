package main

import (
	"fmt"
	"syscall/js"

	"github.com/aasm3535/godom/godom"
)

func main() {
	c := make(chan struct{}, 0)

	fmt.Println("Go WebAssembly Initialized")

	// Simple Counter State
	count := 0

	var render func()

	// Event Handler
	inc := func(this js.Value, args []js.Value) interface{} {
		count++
		fmt.Println("Count:", count)
		render()
		return nil
	}

	render = func() {
		vnode := godom.H("div", nil,
			godom.H("h1", nil, "Hello from goDOM!"),
			godom.H("p", nil, fmt.Sprintf("Count: %d", count)),
			godom.H("button", map[string]interface{}{
				"onClick": inc,
			}, "Increment"),
		)

		godom.Render(vnode, "app")
	}

	// Initial Render
	render()

	<-c
}
