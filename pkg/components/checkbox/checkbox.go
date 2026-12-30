// Package checkbox is the shadcn/ui Checkbox for MyGo: a 16×16 box bound
// to the caller's bool signal, filling with primary and showing a check when
// on.
package checkbox

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/assets/icons"
	"moonshot/pkg/theme"
)

type Props struct {
	// Disabled fades the box to 50% and stops it responding.
	Disabled bool
	// Invalid rings the box with the destructive color, as aria-invalid.
	Invalid bool
	// Title names the box for assistive technology.
	Title string
}

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

// Checkbox draws a box toggling checked.
func Checkbox(checked *ui.Signal[bool], p Props) ui.Element {
	checkedBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
	uncheckedBg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	borderOff := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			return t.Destructive
		}
		return t.Input
	})
	ringColor := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return t.Destructive.Alpha(0.4)
			}
			return t.Destructive.Alpha(0.2)
		}
		return t.Ring.Alpha(0.5)
	})
	focusBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			return t.Destructive
		}
		return t.Ring
	})

	attrs := []s.Attr{
		s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(4), s.BorderWidth(1), s.Padding(0),
		ui.Animate(transition),
		s.Background(func() s.Color {
			if checked.Get() {
				return checkedBg
			}
			return uncheckedBg
		}),
		s.BorderColor(func() s.Color {
			if checked.Get() {
				return checkedBg
			}
			return borderOff
		}),
	}
	if p.Disabled {
		// Disabled halves the opacity itself.
		attrs = append(attrs, s.Cursor(s.CursorDefault))
	} else {
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			s.FocusVisible(
				s.BorderColor(focusBorder),
				s.Shadow(s.BoxShadow{Spread: 3, Color: ringColor}),
			),
		)
	}
	e := ui.CheckboxBase(checked).Style(attrs...).FocusRing(false).Invalid(p.Invalid)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	e.Children(func() {
		ui.Show(func() bool { return checked.Get() }, func() {
			ui.Icon(icons.Check).Style(s.FontSize(14), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })))
		})
	})
	return e
}

// LabelProps composes the text beside the box, as the docs' Field with
// FieldLabel and FieldDescription.
type LabelProps struct {
	Label string
	// Description is muted helper text under the label.
	Description string
	// Normal weights the label 400, as font-normal on the docs' group.
	Normal bool
	// Card frames the row as the docs' FieldLabel wrapping a Field:
	// rounded border, hover wash, primary tint when checked; clicking
	// anywhere on it toggles.
	Card bool
}

// WithLabel draws the box followed by a clickable text label, as an HTML
// label wrapping its input: clicking the text toggles checked too.
func WithLabel(checked *ui.Signal[bool], label string, p Props) ui.Element {
	return With(checked, LabelProps{Label: label}, p)
}

// With draws the box beside a label and optional description; the label
// click toggles as htmlFor does, and Card makes the whole frame clickable.
func With(checked *ui.Signal[bool], lp LabelProps, p Props) ui.Element {
	tk := theme.TokensOf()
	if lp.Card {
		return labelCard(tk, checked, lp, p)
	}
	rowAttrs := []s.Attr{s.Gap(8), s.NoShrink(true)}
	if lp.Description != "" {
		rowAttrs = append(rowAttrs, s.Align(s.Start))
	}
	row := ui.Row().Style(rowAttrs...)
	row.Children(func() {
		box := Checkbox(checked, p)
		if lp.Description != "" {
			box.Style(s.MarginTop(1))
		}
		// The field fades each part once, as the docs' data-disabled: box
		// 0.5 and label 0.5 — never nested, which would stack to 0.25.
		colAttrs := []s.Attr{s.Gap(2)}
		if p.Disabled {
			colAttrs = append(colAttrs, s.Opacity(0.5))
		}
		col := ui.Column().Style(colAttrs...)
		col.Children(func() {
			weight := 500
			if lp.Normal {
				weight = 400
			}
			labelColor := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					return t.Destructive
				}
				return t.Foreground
			})
			tAttrs := []s.Attr{s.FontSize(14), s.FontWeight(weight), s.LineHeight(1.375), s.TextColor(labelColor)}
			if !p.Disabled {
				tAttrs = append(tAttrs, s.Cursor(s.CursorPointer))
			}
			t := ui.Text(lp.Label).Style(tAttrs...)
			if !p.Disabled {
				t.OnClick(func() { checked.Update(func(v bool) bool { return !v }) })
			}
			if lp.Description != "" {
				ui.Text(lp.Description).Style(
					s.FontSize(14), s.LineHeight(1.5),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
		})
	})
	return row
}

// labelCard frames the field as the docs' clickable FieldLabel: rounded
// border, hover wash, and a primary tint once checked.
func labelCard(tk *theme.Tokens, checked *ui.Signal[bool], lp LabelProps, p Props) ui.Element {
	baseBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })
	tintBg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		alpha := float32(0.05)
		if t.Dark {
			alpha = 0.1
		}
		return theme.Over(t.Background, t.Primary.Alpha(alpha))
	})
	hoverBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Background, t.Muted.Alpha(0.5)) })
	baseBorder := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
	tintBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
		alpha := float32(0.3)
		if t.Dark {
			alpha = 0.2
		}
		return theme.Over(t.Background, t.Primary.Alpha(alpha))
	})
	ringColor := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })
	ringBorder := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })

	cardAttrs := []s.Attr{
		s.Padding(10), s.Radius(tk.Radius), s.BorderWidth(1), s.PaddingStart(10),
		s.Background(func() s.Color {
			if checked.Get() {
				return tintBg
			}
			return baseBg
		}),
		s.BorderColor(func() s.Color {
			if checked.Get() {
				return tintBorder
			}
			return baseBorder
		}),
	}
	if p.Disabled {
		cardAttrs = append(cardAttrs, s.Cursor(s.CursorDefault))
	} else {
		cardAttrs = append(cardAttrs,
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(hoverBg)),
			s.FocusWithin(s.BorderColor(ringBorder), s.Shadow(s.BoxShadow{Spread: 3, Color: ringColor})),
		)
	}
	card := ui.Column().Style(cardAttrs...)
	card.Children(func() {
		row := ui.Row().Style(s.Gap(8), s.Align(s.Start), s.NoShrink(true))
		row.Children(func() {
			box := Checkbox(checked, p)
			box.Style(s.MarginTop(1))
			colAttrs := []s.Attr{s.Gap(2)}
			if p.Disabled {
				colAttrs = append(colAttrs, s.Opacity(0.5))
			}
			col := ui.Column().Style(colAttrs...)
			col.Children(func() {
				ui.Text(lp.Label).Style(
					s.FontSize(14), s.FontWeight(500), s.LineHeight(1.375),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				)
				if lp.Description != "" {
					ui.Text(lp.Description).Style(
						s.FontSize(14), s.LineHeight(1.5),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
					)
				}
			})
		})
	})
	if !p.Disabled {
		card.OnClick(func() { checked.Update(func(v bool) bool { return !v }) })
	}
	return card
}
