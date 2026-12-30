// Package button is the shadcn/ui Button for MyGo: six variants and eight
// sizes over the neutral theme.
//
//	button.Button("Save", button.ButtonProps{}).OnClick(func() { save() })
package button

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/pkg/components/internal/addonmark"
	"moonshot/pkg/components/spinner"
	"moonshot/pkg/theme"
)

// Variant picks the surface, matching shadcn's variant prop.
type Variant int

const (
	Default Variant = iota
	Destructive
	Outline
	Secondary
	Ghost
	Link
)

// Size sets height, padding, font size and icon glyph, matching shadcn's
// size prop. The Icon sizes are square and take no label.
type Size int

const (
	SizeDefault Size = iota
	SizeXS
	SizeSM
	SizeLG
	SizeIcon
	SizeIconXS
	SizeIconSM
	SizeIconLG
)

type ButtonProps struct {
	// Variant picks the surface: Default fills with primary, Destructive with
	// the destructive color, Outline sits on the background with a border,
	// Secondary uses a neutral fill, Ghost and Link have no surface.
	Variant Variant
	// Size sets the height (24, 32, 36 or 40), padding and font size; the
	// Icon sizes are square boxes for a lone icon.
	Size Size
	// Icon draws an SVG at the size's glyph (16px default, 12px for XS),
	// shrinking the padding on its side as shadcn's data-icon rules do.
	Icon *ui.SVG
	// IconEnd places Icon after the label instead of before it.
	IconEnd bool
	// Spinner draws the rotating loading arc in the text color; SpinnerEnd
	// places it after the label.
	Spinner    bool
	SpinnerEnd bool
	// Disabled fades the button to 50% and stops it responding.
	Disabled bool
	// Title names the button for assistive technology; set it for icon-only
	// buttons, which have no label to name them.
	Title string
	// Href opens the url when the button is clicked, as buttonVariants on a
	// plain <a>.
	Href string
}

// Button draws a shadcn button with label. Set what it does with OnClick.
func Button(label string, p ButtonProps) ui.Element {
	return StyleButton(ui.ButtonBase(), label, p)
}

// StyleButton gives b, a button of any kind such as a menu trigger
// (ui.MenuBase), the look of Button with label — the asChild escape hatch.
func StyleButton(b ui.Element, label string, p ButtonProps) ui.Element {
	c := ui.Current()
	addonmark.Button()
	tk := theme.TokensOf()
	m := metricsOf(p.Size)
	start := (p.Icon != nil && !p.IconEnd) || (p.Spinner && !p.SpinnerEnd)
	end := (p.Icon != nil && p.IconEnd) || (p.Spinner && p.SpinnerEnd)
	pl, pr := m.paddingX, m.paddingX
	if start {
		pl = m.iconPadding
	}
	if end {
		pr = m.iconPadding
	}

	restBg := theme.Adaptive(func(t *theme.Tokens) style.Color { bg, _, _ := colors(t, p.Variant, rest); return bg })
	restBorder := theme.Adaptive(func(t *theme.Tokens) style.Color { _, border, _ := colors(t, p.Variant, rest); return border })
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color { _, _, fg := colors(t, p.Variant, rest); return fg })
	hoverBg := theme.Adaptive(func(t *theme.Tokens) style.Color { bg, _, _ := colors(t, p.Variant, hover); return bg })

	// nova: rounded-lg (Radius), but the xs and sm sizes drop to
	// min(radius-md, 10/12), which is radius-md (Radius-2).
	radius := tk.Radius
	switch p.Size {
	case SizeXS, SizeSM, SizeIconXS, SizeIconSM:
		radius = tk.Radius - 2
	}
	attrs := []style.Attr{
		style.Height(m.height),
		style.Gap(m.gap),
		style.Radius(radius),
		style.FontSize(m.fontSize),
		style.FontWeight(500),
		style.Cursor(style.CursorPointer),
		style.Background(restBg),
		style.TextColor(fg),
		ui.Animate(transition),
	}
	if m.square > 0 {
		// Center the lone icon: ButtonBase does this itself, but StyleButton
		// also dresses plain rows (a collapsible/menu trigger), which start
		// left-aligned.
		attrs = append(attrs, style.Width(m.square), style.Padding(0), style.Align(style.Center), style.Justify(style.Center))
	} else {
		// Logical sides: the data-icon paddings follow the reading direction,
		// as the ui-rtl variant's pl/pr swap does.
		attrs = append(attrs, style.PaddingY(0), style.PaddingStart(pl), style.PaddingEnd(pr))
	}
	if p.Variant == Outline {
		attrs = append(attrs, style.BorderWidth(1), style.BorderColor(restBorder))
	}
	if p.Disabled {
		// Disabled already dims by half on its own; turn that off and fade the
		// button as one group, as CSS disabled:opacity-50 does.
		b.Disabled(true).DimDisabled(false)
		attrs = append(attrs, style.Opacity(0.5))
	} else {
		attrs = append(attrs,
			style.Hover(style.Background(hoverBg)),
			style.Pressed(style.Background(hoverBg), style.Translate(0, 1)),
		)
		ring := theme.Adaptive(func(t *theme.Tokens) style.Color {
			if p.Variant == Destructive {
				if t.Dark {
					return t.Destructive.Alpha(0.4)
				}
				return t.Destructive.Alpha(0.2)
			}
			return t.Ring.Alpha(0.5)
		})
		focusAttrs := []style.Attr{style.Shadow(style.BoxShadow{Spread: 3, Color: ring})}
		if p.Variant == Outline {
			focusAttrs = append(focusAttrs, style.BorderWidth(1), style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })))
		}
		attrs = append(attrs, style.FocusVisible(focusAttrs...))
	}
	b.FocusRing(false).Style(attrs...)
	if p.Title != "" {
		b.Label(p.Title)
	}
	if p.Href != "" && !p.Disabled {
		b.OnClick(func() {
			c.OpenURL(p.Href)
		})
	}

	var hovered *ui.Signal[bool]
	if p.Variant == Link && !p.Disabled {
		hovered = ui.NewSignal(false)
		b.OnHover(hovered.Set)
	}

	slot := func(atEnd bool) {
		if p.Spinner && p.SpinnerEnd == atEnd {
			spinner.Spinner().Style(style.FontSize(m.glyph), style.TextColor(fg))
		} else if p.Icon != nil && p.IconEnd == atEnd {
			ui.Icon(p.Icon).Style(style.FontSize(m.glyph), style.TextColor(fg))
		}
	}
	b.Children(func() {
		slot(false)
		if label != "" {
			t := ui.Text(label).Style(style.SingleLine(true))
			if p.Variant == Link {
				t.Style(style.UnderlineOffset(4))
				if hovered != nil {
					t.Style(style.Underline(hovered))
				}
			}
		}
		slot(true)
	})
	return b
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

type metrics struct {
	height, paddingX, iconPadding, gap, fontSize, glyph, square float32
}

// metricsOf mirrors nova's cn-button-size-*: default h-8 px-2.5, xs h-6,
// sm h-7, lg h-9; icons square. iconPadding is the has-data-[icon=inline-*]
// side padding (pl-2 / pr-2, xs/sm: 1.5).
func metricsOf(s Size) metrics {
	m := metrics{height: 32, paddingX: 10, iconPadding: 8, gap: 6, fontSize: 14, glyph: 16}
	switch s {
	case SizeXS:
		m = metrics{height: 24, paddingX: 8, iconPadding: 6, gap: 4, fontSize: 12, glyph: 12}
	case SizeSM:
		m = metrics{height: 28, paddingX: 10, iconPadding: 6, gap: 4, fontSize: 12.8, glyph: 14}
	case SizeLG:
		m = metrics{height: 36, paddingX: 10, iconPadding: 8, gap: 6, fontSize: 14, glyph: 18}
	case SizeIcon:
		m = metrics{height: 32, square: 32, gap: 6, fontSize: 14, glyph: 16}
	case SizeIconXS:
		m = metrics{height: 24, square: 24, gap: 4, fontSize: 12, glyph: 12}
	case SizeIconSM:
		// nova's icon-sm sets no svg size: the base size-4 (16) stays.
		m = metrics{height: 28, square: 28, gap: 4, fontSize: 12.8, glyph: 16}
	case SizeIconLG:
		m = metrics{height: 36, square: 36, gap: 6, fontSize: 14, glyph: 16}
	}
	return m
}

type state int

const (
	rest  state = iota
	hover       // shadcn has no separate pressed color; press keeps the hover look
)

func colors(tk *theme.Tokens, v Variant, s state) (bg, border, fg style.Color) {
	page := tk.Background
	switch v {
	case Destructive:
		// nova: bg-destructive/10 text-destructive, hover /20; dark /20, hover /30.
		a := float32(0.1)
		if tk.Dark {
			a = 0.2
		}
		if s == hover {
			a += 0.1
		}
		return theme.Over(page, tk.Destructive.Alpha(a)), style.Transparent, tk.Destructive
	case Outline:
		bg, border, fg = page, tk.Border, tk.Foreground
		if tk.Dark {
			bg, border = theme.Over(page, tk.Input.Alpha(0.3)), tk.Input
		}
		if s == hover {
			bg = tk.Muted
			if tk.Dark {
				bg = theme.Over(page, tk.Input.Alpha(0.5))
			}
		}
		return bg, border, fg
	case Secondary:
		bg = tk.Secondary
		if s == hover {
			bg = tk.Secondary.MixOklab(tk.Foreground, 0.05)
		}
		return bg, style.Transparent, tk.SecondaryForeground
	case Ghost:
		if s == hover {
			bg = tk.Muted
			if tk.Dark {
				bg = tk.Muted.Alpha(0.5)
			}
			return bg, style.Transparent, tk.Foreground
		}
		return style.Transparent, style.Transparent, tk.Foreground
	case Link:
		return style.Transparent, style.Transparent, tk.Primary
	default:
		bg = tk.Primary
		if s == hover {
			bg = theme.Over(page, tk.Primary.Alpha(0.8))
		}
		return bg, style.Transparent, tk.PrimaryForeground
	}
}
