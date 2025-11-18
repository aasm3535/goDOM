package godom

import "syscall/js"

var rootVNode VNode

// Render mounts the VNode to the container
func Render(vnode VNode, containerID string) {
	container := document.Call("getElementById", containerID)
	
	if rootVNode.DOMElement.IsUndefined() || rootVNode.DOMElement.IsNull() {
		// First render
		container.Set("innerHTML", "")
		rootVNode = Diff(VNode{}, vnode)
		container.Call("appendChild", rootVNode.DOMElement)
	} else {
		// Update
		rootVNode = Diff(rootVNode, vnode)
	}
}
