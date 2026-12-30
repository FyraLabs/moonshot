// Package addonmark lets button and kbd report themselves to an open
// input-group addon, as CSS has-[>button] / has-[>kbd]: the addon pulls
// toward the border when it holds one.
package addonmark

// stack points at the innermost open addon's pull.
var stack *float32

// Push opens an addon, returning the restore for Pop; reset the pull for
// this frame's content.
func Push(pull *float32) *float32 {
	prev := stack
	*pull = 0
	stack = pull
	return prev
}

// Pop restores the enclosing addon.
func Pop(prev *float32) { stack = prev }

// Button reports a button built inside the open addon: 0.3rem = 4.8px.
func Button() {
	if stack != nil && *stack < 4.8 {
		*stack = 4.8
	}
}

// Kbd reports a kbd built inside the open addon: 0.15rem = 2.4px.
func Kbd() {
	if stack != nil && *stack < 2.4 {
		*stack = 2.4
	}
}
