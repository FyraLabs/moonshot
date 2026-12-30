//go:build !js || !wasm

// Package viewport exposes the host viewport width to responsive examples.
package viewport

import "github.com/egoist/mygo/ui"

// Width returns a reactive reader for the host viewport width.
func Width() func() float32 {
	size := ui.Current().Size()
	return func() float32 { return size.Get().Width }
}
