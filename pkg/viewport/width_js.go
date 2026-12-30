//go:build js && wasm

// Package viewport exposes the host viewport width to responsive examples.
package viewport

import (
	"syscall/js"

	"github.com/egoist/mygo/ui"
)

// Width returns a reactive reader for the outermost same-origin browser viewport.
// In a cross-origin frame it falls back to the current frame's viewport.
func Width() func() float32 {
	window := js.Global().Get("window")
	host := window
	func() {
		defer func() { _ = recover() }()
		top := window.Get("top")
		_ = top.Get("innerWidth")
		host = top
	}()
	width := ui.NewSignal(float32(host.Get("innerWidth").Float()))
	resize := js.FuncOf(func(js.Value, []js.Value) any {
		width.Set(float32(host.Get("innerWidth").Float()))
		return nil
	})
	host.Call("addEventListener", "resize", resize)
	ui.OnCleanup(func() {
		host.Call("removeEventListener", "resize", resize)
		resize.Release()
	})
	return width.Get
}
