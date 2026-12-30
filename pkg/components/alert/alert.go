// Package alert is the shadcn/ui Alert for MyGo: an inline callout with a
// title, description and optional leading icon.
package alert

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/pkg/theme"
)

type Variant int

const (
	Default Variant = iota
	Destructive
)

type Props struct {
	// Variant picks the colors: Destructive paints the text and icon with the
	// destructive color, the card surface and its border stay as the default.
	Variant Variant
	// Icon draws a leading 16px SVG at the title's line, as shadcn's
	// translate-y-0.5.
	Icon *ui.SVG
	// Action builds an action element (e.g. a Button) at the callout's top
	// trailing corner, as AlertAction; the text keeps clear of it.
	Action func()
}

// Alert draws the callout with title and description.
func Alert(title, description string, p Props) ui.Element {
	tk := theme.TokensOf()
	fg, border := tk.Foreground, tk.Border
	if p.Variant == Destructive {
		// As shadcn's destructive variant: the text and icon turn colors, the
		// card surface and its border stay as the default.
		fg = tk.Destructive
	}
	// py-2 px-2.5, or pr-18 with an action so the text clears it.
	pad := []s.Attr{s.Padding(8, 10)}
	if p.Action != nil {
		pad = []s.Attr{s.PaddingY(8), s.PaddingStart(10), s.PaddingEnd(72)}
	}
	attrs := append([]s.Attr{
		s.Gap(8), s.Radius(tk.Radius), s.BorderWidth(1), s.BorderColor(border),
		s.Background(tk.Card), s.TextColor(fg), s.NoShrink(true),
	}, pad...)
	e := ui.Row().Style(attrs...)
	e.Children(func() {
		if p.Icon != nil {
			// At the top with the title, not centered on the whole callout.
			// Icon and title inherit the callout's TextColor, so restyling the
			// returned element recolors them, as shadcn's text-current.
			ui.Icon(p.Icon).Style(s.FontSize(16), s.AlignSelf(s.Start), s.Padding(2, 0, 0, 0))
		}
		text := ui.Column().Style(s.Gap(2), s.Grow(1))
		text.Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(20))
			}
			if description != "" {
				desc := tk.MutedForeground
				if p.Variant == Destructive {
					desc = tk.Destructive.Alpha(0.9)
				}
				ui.Text(description).Style(s.FontSize(14), s.FixedLineHeight(20), s.TextColor(desc))
			}
		})
		if p.Action != nil {
			ui.Row().Style(s.Position(s.Absolute), s.Top(8), s.InsetEnd(8)).Children(p.Action)
		}
	})
	return e
}
