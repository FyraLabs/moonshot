// Package progress is the shadcn/ui Progress for MyGo: a rounded track
// filling toward a value between 0 and 100, with an optional label and value
// row above it.
package progress

import (
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/pkg/theme"
)

var fill = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Props configures the label row drawn above the bar.
type Props struct {
	// Label captions the bar, as ProgressLabel; empty skips the row.
	Label string
	// ShowValue shows the percentage at the row's end, as ProgressValue.
	ShowValue bool
	// ValueText overrides the percentage text, e.g. Arabic-Indic numerals;
	// empty formats Value as "56%".
	ValueText string
}

// Progress draws the bar at value percent (0..100). Width comes from the
// caller (s.Width(s.Fill) or s.Width(...)); the track is 4 DIPs tall, as h-1.
func Progress(value float64) ui.Element {
	return Colored(value, theme.TokensOf().Primary)
}

// Colored draws a progress bar with a state-specific fill.
func Colored(value float64, color s.Color) ui.Element {
	tk := theme.TokensOf()
	v := float32(max(0, min(100, value)))
	track := ui.Box().Style(
		s.Height(4), s.Radius(999), s.Background(tk.Muted), s.NoShrink(true), s.Overflow(s.Clip),
	).Role(ui.RoleProgress).Range(0, 100, float64(v))
	track.Children(func() {
		ui.Box().Style(s.Height(s.Fill), s.Background(color), s.Width(s.Percent(v)), s.Radius(999))
	})
	return track
}

// With draws the bar with a label row above it: the label at the start and,
// when ShowValue is set, the percentage at the end, as the docs'
// ProgressLabel and ProgressValue children.
func With(value float64, p Props) ui.Element {
	tk := theme.TokensOf()
	if p.Label == "" && !p.ShowValue {
		return Progress(value)
	}
	e := ui.Column().Style(s.Gap(12), s.Width(s.Fill))
	if p.Label != "" {
		e.Label(p.Label)
	}
	e.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			if p.Label != "" {
				ui.Text(p.Label).Style(s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
			}
			if p.ShowValue {
				text := p.ValueText
				if text == "" {
					text = strconv.Itoa(int(math.Round(value))) + "%"
				}
				ui.Text(text).Style(s.FontSize(14), s.TextColor(tk.MutedForeground), s.MarginStart(s.AutoMargin))
			}
		})
		bar := Progress(value)
		if p.Label != "" {
			bar.Label(p.Label)
		}
		bar.Style(s.Width(s.Fill))
	})
	return e
}
