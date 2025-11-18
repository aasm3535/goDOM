package godom

import "syscall/js"

// VNode represents a virtual DOM node
type VNode struct {
	Tag      string
	Props    map[string]interface{}
	Children []VNode
	Text     string
	Key      string
	// DOMElement is a reference to the real DOM element (js.Value)
	DOMElement js.Value
}

// Component is an interface for stateful components (future use)
type Component interface {
	Render() VNode
}

// H is a helper function to create VNodes easily
func H(tag string, props map[string]interface{}, children ...interface{}) VNode {
	vnode := VNode{
		Tag:   tag,
		Props: props,
	}

	for _, child := range children {
		switch c := child.(type) {
		case VNode:
			vnode.Children = append(vnode.Children, c)
		case string:
			// Create a text node
			vnode.Children = append(vnode.Children, VNode{Text: c})
		}
	}

	return vnode
}
