// Package theme is the shared shadcn/ui foundation for components: the
// semantic tokens (neutral base color, new-york-v4), light/dark application,
// and color math. Call Apply at the top of each view, then read colors with
// TokensOf.
package theme

import (
	"runtime"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tokens are the shadcn semantic colors (neutral base color, new-york-v4),
// converted from the theme's oklch CSS variables. Radius is --radius in px;
// components use rounded-md = Radius-2.
//
// The colors of Light and Dark are concrete; those of TokensOf are pairs of
// them that follow the window's light or dark appearance at paint time.
type Tokens struct {
	Dark                           bool
	Background, Foreground         s.Color
	Card                           s.Color
	Popover                        s.Color
	Primary, PrimaryForeground     s.Color
	Secondary, SecondaryForeground s.Color
	Muted, MutedForeground         s.Color
	Accent, AccentForeground       s.Color
	Destructive                    s.Color
	Border, Input, Ring            s.Color
	// Sidebar is --sidebar: the column's own surface, off the content's.
	Sidebar s.Color
	// Chart holds --chart-1..5: the default series colors.
	Chart  [5]s.Color
	Radius float32
}

var lightTokens = Tokens{
	Background:          OKLCH(1, 0, 0),
	Foreground:          s.Hex("#16243d"),
	Card:                OKLCH(1, 0, 0),
	Popover:             OKLCH(1, 0, 0),
	Primary:             s.Hex("#224c9e"),
	PrimaryForeground:   OKLCH(0.985, 0, 0),
	Secondary:           OKLCH(0.97, 0, 0),
	SecondaryForeground: OKLCH(0.205, 0, 0),
	Muted:               s.Hex("#eef3fa"),
	MutedForeground:     s.Hex("#53647c"),
	Accent:              OKLCH(0.97, 0, 0),
	AccentForeground:    OKLCH(0.205, 0, 0),
	Destructive:         s.Hex("#b42332"),
	Border:              s.Hex("#d8e0ec"),
	Input:               s.Hex("#acbbcf"),
	Ring:                s.Hex("#386dc2"),
	Sidebar:             OKLCH(0.985, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.646, 0.222, 41.116),
		OKLCH(0.6, 0.118, 184.704),
		OKLCH(0.398, 0.07, 227.392),
		OKLCH(0.828, 0.189, 84.429),
		OKLCH(0.769, 0.188, 70.08),
	},
	Radius: 10,
}

var darkTokens = Tokens{
	Dark:                true,
	Background:          s.Hex("#101621"),
	Foreground:          s.Hex("#edf3ff"),
	Card:                s.Hex("#171f2d"),
	Popover:             OKLCH(0.205, 0, 0),
	Primary:             s.Hex("#a0c2ff"),
	PrimaryForeground:   s.Hex("#102344"),
	Secondary:           OKLCH(0.269, 0, 0),
	SecondaryForeground: OKLCH(0.985, 0, 0),
	Muted:               s.Hex("#222e41"),
	MutedForeground:     s.Hex("#aebdd3"),
	Accent:              OKLCH(0.269, 0, 0),
	AccentForeground:    OKLCH(0.985, 0, 0),
	Destructive:         OKLCH(0.704, 0.191, 22.216),
	Border:              OKLCH(1, 0, 0).Alpha(0.10),
	Input:               OKLCH(1, 0, 0).Alpha(0.15),
	Ring:                s.Hex("#93bcff"),
	Sidebar:             OKLCH(0.205, 0, 0),
	Chart: [5]s.Color{
		OKLCH(0.488, 0.243, 264.376),
		OKLCH(0.696, 0.17, 162.48),
		OKLCH(0.769, 0.188, 70.08),
		OKLCH(0.627, 0.265, 303.9),
		OKLCH(0.645, 0.246, 16.439),
	},
	Radius: 10,
}

// adaptiveTokens pairs every light token with its dark counterpart, so a
// color read from TokensOf follows the window's appearance at paint time.
var adaptiveTokens = Tokens{
	Background:          s.LightDark(lightTokens.Background, darkTokens.Background),
	Foreground:          s.LightDark(lightTokens.Foreground, darkTokens.Foreground),
	Card:                s.LightDark(lightTokens.Card, darkTokens.Card),
	Popover:             s.LightDark(lightTokens.Popover, darkTokens.Popover),
	Primary:             s.LightDark(lightTokens.Primary, darkTokens.Primary),
	PrimaryForeground:   s.LightDark(lightTokens.PrimaryForeground, darkTokens.PrimaryForeground),
	Secondary:           s.LightDark(lightTokens.Secondary, darkTokens.Secondary),
	SecondaryForeground: s.LightDark(lightTokens.SecondaryForeground, darkTokens.SecondaryForeground),
	Muted:               s.LightDark(lightTokens.Muted, darkTokens.Muted),
	MutedForeground:     s.LightDark(lightTokens.MutedForeground, darkTokens.MutedForeground),
	Accent:              s.LightDark(lightTokens.Accent, darkTokens.Accent),
	AccentForeground:    s.LightDark(lightTokens.AccentForeground, darkTokens.AccentForeground),
	Destructive:         s.LightDark(lightTokens.Destructive, darkTokens.Destructive),
	Border:              s.LightDark(lightTokens.Border, darkTokens.Border),
	Input:               s.LightDark(lightTokens.Input, darkTokens.Input),
	Ring:                s.LightDark(lightTokens.Ring, darkTokens.Ring),
	Sidebar:             s.LightDark(lightTokens.Sidebar, darkTokens.Sidebar),
	Chart: [5]s.Color{
		s.LightDark(lightTokens.Chart[0], darkTokens.Chart[0]),
		s.LightDark(lightTokens.Chart[1], darkTokens.Chart[1]),
		s.LightDark(lightTokens.Chart[2], darkTokens.Chart[2]),
		s.LightDark(lightTokens.Chart[3], darkTokens.Chart[3]),
		s.LightDark(lightTokens.Chart[4], darkTokens.Chart[4]),
	},
	Radius: lightTokens.Radius,
}

var desktopTokens = Tokens{
	Background: s.Palette.Background, Foreground: s.Palette.Text,
	Card: s.Palette.Surface, Popover: s.Palette.Surface,
	Primary: s.Palette.Accent, PrimaryForeground: s.Palette.AccentText,
	Secondary: s.Palette.Surface, SecondaryForeground: s.Palette.Text,
	Muted: s.Palette.Surface, MutedForeground: s.Palette.TextMuted,
	Accent: s.Palette.SurfaceHover, AccentForeground: s.Palette.Text,
	Destructive: s.Palette.Danger, Border: s.Palette.Border,
	Input: s.Palette.BorderStrong, Ring: s.Palette.Focus, Radius: 10,
}

func (t *Tokens) Indicator() s.Color {
	if t.Primary == s.Palette.Accent {
		return s.Palette.Focus
	}
	return t.Primary
}

// Light returns a copy of the light tokens.
func Light() Tokens { return lightTokens }

// Dark returns a copy of the dark tokens.
func Dark() Tokens { return darkTokens }

var lightTheme, darkTheme = themeOf(&lightTokens), themeOf(&darkTokens)

func themeOf(t *Tokens) *ui.Theme {
	selection := t.Primary.Alpha(0.2)
	scrollbar := t.Foreground.Alpha(0.32)
	if t.Dark {
		selection = t.Primary.Alpha(0.3)
	}
	return &ui.Theme{
		Dark:           t.Dark,
		Font:           "Instrument Sans",
		Background:     t.Background,
		Surface:        t.Secondary,
		SurfaceHover:   t.Accent,
		Border:         t.Border,
		Text:           t.Foreground,
		TextMuted:      t.MutedForeground,
		Accent:         t.Primary,
		AccentText:     t.PrimaryForeground,
		Danger:         t.Destructive,
		Selection:      selection,
		Focus:          t.Ring.Alpha(0.5),
		FocusRingWidth: 3,
		Scrollbar:      scrollbar,
		TooltipDelay:   -1, // show at once, as shadcn's delayDuration=0
		Radius:         t.Radius - 2,
		FontSize:       14,
	}
}

// Apply makes the window use the shadcn light or dark theme, following the
// system appearance. Call it once at the top of the view.
func Apply() {
	ui.Current().SetThemes(lightTheme, darkTheme)
}

// tokenOverrides holds the scoped token sets of the WithTokens builds in
// flight, keyed by the ui.Theme their children build under.
var tokenOverrides = map[*ui.Theme]*Tokens{}

// override returns the tokens WithTokens put the elements being made under.
func override() (*Tokens, bool) {
	th := ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
	t, ok := tokenOverrides[th]
	return t, ok
}

// WithTokens builds content under a recolored token set, as the docs' themed
// previews: components built inside read the override through TokensOf.
func WithTokens(t Tokens, content func()) ui.Element {
	th := themeOf(&t)
	tokenOverrides[th] = &t
	e := ui.Themed(th)
	e.Children(content)
	delete(tokenOverrides, th)
	return e
}

// Adaptive returns a color for the light and the dark appearance, chosen at
// paint time: pick receives the light or the dark tokens. Use it for a color
// whose value differs by appearance, as an alpha or a composite over another
// token; a token read from TokensOf already follows the appearance.
func Adaptive(pick func(*Tokens) s.Color) s.Color {
	if t, ok := override(); ok {
		return pick(t)
	}
	if runtime.GOOS == "linux" {
		dark := desktopTokens
		dark.Dark = true
		return s.LightDark(pick(&desktopTokens), pick(&dark))
	}
	return s.LightDark(pick(&lightTokens), pick(&darkTokens))
}

// TokensOf returns the tokens matching the window's appearance, or the
// WithTokens override the caller builds under. The colors follow a change of
// appearance; Radius and the rest are fixed.
func TokensOf() *Tokens {
	if t, ok := override(); ok {
		return t
	}
	if runtime.GOOS == "linux" {
		return &desktopTokens
	}
	return &adaptiveTokens
}

// Over composites top onto opaque base, as CSS bg-color/alpha over the page.
func Over(base, top s.Color) s.Color {
	if base.Token() != 0 {
		return top
	}
	return top.Over(base)
}
