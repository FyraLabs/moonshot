// Package spinner is the shadcn/ui Spinner for MyGo: a rotating indicator showing
// a loading state, sized by FontSize on the returned element (16 default).
package spinner

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/assets/icons"
	"moonshot/pkg/theme"
)

// Spinner draws the rotating indicator in the muted color, as an svg inheriting
// its context's text color; set TextColor to override it.
func Spinner() ui.Element {
	return With(icons.Loader)
}

// With is Spinner turning icon instead of the default loader: replace the
// glyph to customize the loading indicator, as editing Spinner's icon.
func With(icon *ui.SVG) ui.Element {
	tk := theme.TokensOf()
	// One linear turn a second, forever, as CSS animate-spin.
	spin := ui.Loop(time.Second, ui.Linear)
	return ui.Icon(icon).Style(
		s.FontSize(16),
		s.TextColor(tk.MutedForeground),
		s.Rotate(func() float32 { return 360 * spin.Get() }),
	).Role(ui.RoleStatus).Label("Loading")
}
