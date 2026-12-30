//go:build !linux

package main

import (
	_ "embed"
	"moonshot/pkg/theme"
	"moonshot/util"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed assets/InstrumentSans.ttf
var interfaceFont []byte

var (
	successColor = s.LightDark(s.Hex("#137150"), s.Hex("#77dfb3"))
	warningColor = s.LightDark(s.Hex("#905300"), s.Hex("#f3be6a"))
)

func applyAppearance() {
	util.LogError("load font", ui.RegisterFont(interfaceFont, "Instrument Sans"))
	theme.Apply()
}
