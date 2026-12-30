//go:build !linux

package main

import (
	_ "embed"
	"log"
	"moonshot/pkg/theme"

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
	if err := ui.RegisterFont(interfaceFont, "Instrument Sans"); err != nil {
		log.Print(err)
	}
	theme.Apply()
}
