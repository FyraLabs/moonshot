package main

import (
	_ "embed"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/pkg/components/button"
	"moonshot/pkg/theme"
)

//go:embed assets/InstrumentSans.ttf
var interfaceFont []byte

var (
	successColor = s.LightDark(s.Hex("#137150"), s.Hex("#77dfb3"))
	warningColor = s.LightDark(s.Hex("#905300"), s.Hex("#f3be6a"))
)

func stepSegment(active, working bool, color s.Color) {
	tk := theme.TokensOf()
	segment := ui.Box().Style(s.Height(5), s.Radius(3))
	switch {
	case working:
		pulse := ui.Keyframes([]ui.Keyframe{
			{Value: 1},
			{At: 750 * time.Millisecond, Value: 0.26, Ease: ui.EaseInOut},
			{At: 1500 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
		}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		segment.Style(s.Background(color), s.Opacity(pulse.Get))
	case active:
		segment.Style(s.Background(color))
	default:
		segment.Style(s.Background(tk.Primary.Alpha(0.055)), s.BorderColor(tk.Primary.Alpha(0.45)), s.BorderWidth(1))
	}
}

func toolButton(text string, glyph *ui.SVG, click func()) ui.Element {
	return button.Button(text, button.ButtonProps{Variant: button.Ghost, Icon: glyph, Size: button.SizeLG}).Style(s.TextColor(theme.TokensOf().MutedForeground)).OnClick(click)
}

func caption(glyph *ui.SVG, label string, color s.Color) {
	ui.Row().Style(s.Gap(8), s.TextColor(color), s.FontSize(14)).Children(func() {
		ui.Icon(glyph).Style(s.FontSize(18), s.NoShrink(true))
		ui.Text(label).Style(s.MinWidth(0))
	})
}
