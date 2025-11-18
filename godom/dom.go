package godom

import "syscall/js"

var document = js.Global().Get("document")

// CreateDOMElement creates a real DOM element from a VNode
func CreateDOMElement(vnode VNode) js.Value {
	if vnode.Text != "" {
		return document.Call("createTextNode", vnode.Text)
	}

	el := document.Call("createElement", vnode.Tag)

	for key, value := range vnode.Props {
		if key == "onClick" {
			// Handle events
			fn := value.(func(js.Value, []js.Value) interface{})
			cb := js.FuncOf(fn)
			// Note: We need to manage lifecycle of callbacks to avoid leaks in a real app
			el.Call("addEventListener", "click", cb)
		} else {
			el.Set(key, value)
		}
	}

	for _, child := range vnode.Children {
		childEl := CreateDOMElement(child)
		el.Call("appendChild", childEl)
	}

	return el
}
