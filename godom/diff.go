package godom

import (
	"syscall/js"
)

// Diff compares two VNodes and updates the DOM
func Diff(oldVNode, newVNode VNode) VNode {
	// If the old node is empty (initial render), create the new one
	if oldVNode.DOMElement.IsUndefined() || oldVNode.DOMElement.IsNull() {
		newVNode.DOMElement = CreateDOMElement(newVNode)
		return newVNode
	}

	// If tags are different, replace the whole node
	if oldVNode.Tag != newVNode.Tag {
		newVNode.DOMElement = CreateDOMElement(newVNode)
		oldVNode.DOMElement.Call("replaceWith", newVNode.DOMElement)
		return newVNode
	}

	// If it's a text node and text changed
	if oldVNode.Tag == "" {
		if oldVNode.Text != newVNode.Text {
			oldVNode.DOMElement.Set("nodeValue", newVNode.Text)
		}
		newVNode.DOMElement = oldVNode.DOMElement
		return newVNode
	}

	// Update element reference
	newVNode.DOMElement = oldVNode.DOMElement

	// Update properties
	updateProps(oldVNode.DOMElement, oldVNode.Props, newVNode.Props)

	// Diff children
	// This is a simplified diffing for children (assuming same order/count for now or simple replacement)
	// A real implementation would use keys to reorder
	
	// For simplicity in this version:
	// 1. Update existing children
	// 2. Append new children
	// 3. Remove extra children
	
	oldChildren := oldVNode.Children
	newChildren := newVNode.Children
	
	max := len(oldChildren)
	if len(newChildren) > max {
		max = len(newChildren)
	}

	var finalChildren []VNode

	for i := 0; i < max; i++ {
		if i < len(oldChildren) && i < len(newChildren) {
			// Update existing
			child := Diff(oldChildren[i], newChildren[i])
			finalChildren = append(finalChildren, child)
		} else if i >= len(oldChildren) {
			// New child
			childEl := CreateDOMElement(newChildren[i])
			newChildren[i].DOMElement = childEl
			newVNode.DOMElement.Call("appendChild", childEl)
			finalChildren = append(finalChildren, newChildren[i])
		} else if i >= len(newChildren) {
			// Remove child
			oldChildren[i].DOMElement.Call("remove")
		}
	}
	
	newVNode.Children = finalChildren

	return newVNode
}

func updateProps(el js.Value, oldProps, newProps map[string]interface{}) {
	// Remove old props
	for key := range oldProps {
		if _, ok := newProps[key]; !ok {
			el.Call("removeAttribute", key)
			// Note: Event listeners are tricky to remove without keeping reference to the function
			// For this simple version, we might leak listeners if we don't handle them carefully
		}
	}

	// Set new/updated props
	for key, value := range newProps {
		if key == "onClick" {
			// For events, we should ideally remove the old one and add the new one
			// Or use a stable handler that calls the current prop
			// Simplified: just adding new one (WARNING: this adds duplicate listeners if not careful)
			// Better approach: Assign to 'onclick' property if supported, or manage listeners map
			
			// Using 'onclick' property for simplicity to avoid duplicates
			fn := value.(func(js.Value, []js.Value) interface{})
			cb := js.FuncOf(fn)
			el.Set("onclick", cb)
		} else if oldValue, ok := oldProps[key]; !ok || oldValue != value {
			el.Set(key, value)
		}
	}
}
