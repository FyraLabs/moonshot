// Package badge is the shadcn/ui Badge for MyGo: a small pill labeling
// status or counts, with icons or a spinner at either end.
package badge

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/pkg/components/spinner"
	"moonshot/pkg/theme"
)

type Variant int

const (
	Default Variant = iota
	Secondary
	Destructive
	Outline
	Ghost
	Link
)

type Props struct {
	// Variant picks the surface: Default fills with primary, Secondary
	// with a neutral fill, Destructive tints with the destructive color,
	// Outline sits on the page with a border, Ghost rests transparent
	// until hovered, Link reads as a primary-colored link.
	Variant Variant
	// Icon draws a 12px SVG; IconEnd places it after the label, as
	// data-icon="inline-end" (the default is inline-start).
	Icon    *ui.SVG
	IconEnd bool
	// Spinner draws a 12px spinner; SpinnerEnd places it after the label.
	Spinner    bool
	SpinnerEnd bool
	// Color and TextColor override the variant surface, as custom classes
	// like bg-green-50 text-green-700 do. The unset colors keep the variant.
	Color     s.Color
	TextColor s.Color
	// Href opens the url when the badge is clicked, as render={<a>}.
	Href string
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Badge draws a pill with label.
func Badge(label string, p Props) ui.Element {
	c := ui.Current()
	start := (p.Icon != nil && !p.IconEnd) || (p.Spinner && !p.SpinnerEnd)
	end := (p.Icon != nil && p.IconEnd) || (p.Spinner && p.SpinnerEnd)
	// px-2, with the icon side at pl-1.5 / pr-1.5, logical as the RTL
	// variant swaps them.
	pl, pr := float32(8), float32(8)
	if start {
		pl = 6
	}
	if end {
		pr = 6
	}
	attrs := []s.Attr{
		s.Height(20),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(4),
		s.PaddingY(2), s.PaddingStart(pl), s.PaddingEnd(pr),
		s.Radius(999),
		s.FontSize(12),
		s.FontWeight(500),
		s.NoShrink(true),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
		ui.Animate(transition),
	}

	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	var hoverAttrs []s.Attr
	switch p.Variant {
	case Secondary:
		attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary })))
		fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.SecondaryForeground })
		if p.Href != "" {
			hoverAttrs = append(hoverAttrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Secondary.Alpha(0.8) })))
		}
	case Destructive:
		attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			a := float32(0.1)
			if t.Dark {
				a = 0.2
			}
			return theme.Over(t.Background, t.Destructive.Alpha(a))
		})))
		fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
		if p.Href != "" {
			// [a]:hover:bg-destructive/20 in both appearances.
			hoverAttrs = append(hoverAttrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
				return theme.Over(t.Background, t.Destructive.Alpha(0.2))
			})))
		}
	case Outline:
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
		if p.Href != "" {
			hoverAttrs = append(hoverAttrs,
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		}
	case Ghost:
		hoverAttrs = append(hoverAttrs,
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return t.Muted.Alpha(0.5)
				}
				return t.Muted
			})),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	case Link:
		fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
	default:
		attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })))
		fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })
		if p.Href != "" {
			hoverAttrs = append(hoverAttrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
				return theme.Over(t.Background, t.Primary.Alpha(0.8))
			})))
		}
	}
	if p.Color.IsSet() {
		attrs = append(attrs, s.Background(p.Color))
		hoverAttrs = nil
	}
	if p.TextColor.IsSet() {
		fg = p.TextColor
	}
	attrs = append(attrs, s.TextColor(fg))
	if len(hoverAttrs) > 0 {
		attrs = append(attrs, s.Hover(hoverAttrs...))
	}
	if p.Href != "" {
		// focus-visible:border-ring focus-visible:ring-[3px] ring-ring/50
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			s.FocusVisible(
				s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
				s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
			),
		)
	}

	e := ui.Row().Style(attrs...)
	if p.Href != "" {
		e.Focusable().Role(ui.RoleLink).Label(label)
		e.OnClick(func() {
			c.OpenURL(p.Href)
		})
	}
	var hovered *ui.Signal[bool]
	if p.Variant == Link {
		hovered = ui.NewSignal(false)
		e.OnHover(hovered.Set)
	}

	slot := func(atEnd bool) {
		if p.Spinner && p.SpinnerEnd == atEnd {
			spinner.Spinner().Style(s.FontSize(12), s.TextColor(fg))
		} else if p.Icon != nil && p.IconEnd == atEnd {
			ui.Icon(p.Icon).Style(s.FontSize(12), s.TextColor(fg))
		}
	}
	e.Children(func() {
		slot(false)
		if label != "" {
			t := ui.Text(label).Style(s.SingleLine(true))
			if p.Variant == Link {
				t.Style(s.UnderlineOffset(4))
				if hovered != nil {
					t.Style(s.Underline(hovered))
				}
			}
		}
		slot(true)
	})
	return e
}
