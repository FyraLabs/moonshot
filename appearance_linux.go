package main

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/godbus/dbus/v5"
	"moonshot/util"
)

var (
	successColor = s.Palette.Success
	warningColor = s.Palette.Warning
)

type desktopSettings map[string]map[string]dbus.Variant

const (
	kde        = "org.kde.kdeglobals."
	gnome      = "org.gnome.desktop.interface"
	appearance = "org.freedesktop.appearance"
	portal     = "org.freedesktop.portal.Settings"
)

func applyAppearance() {
	c, win := ui.Current(), mygo.CurrentWindow()
	ctx, cancel := context.WithCancel(context.Background())
	ui.OnCleanup(cancel)
	var settings desktopSettings
	update := func() {
		if ctx.Err() != nil {
			return
		}
		p := c.Preferences()
		family, size := settings.font()
		t := settings.palette(win.NativeHandle(), p)
		t.Font = family
		c.SetTheme(t)
		zoom := size / 14 * p.TextScale
		if zoom != c.Zoom() {
			c.SetZoom(zoom)
			scale := float64(max(1, zoom))
			win.SetMinimumSize(int(math.Ceil(minWidth*scale)), int(math.Ceil(minHeight*scale)))
		}
	}
	update()
	ui.OnCleanup(mygo.Theme.OnUpdated(func() { c.Post(update) }))
	go followDesktop(ctx, func(next desktopSettings) {
		c.Post(func() {
			if ctx.Err() == nil {
				settings = next
				settings.styleHeader()
				update()
			}
		})
	})
}

func followDesktop(ctx context.Context, apply func(desktopSettings)) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		slog.Warn("could not follow desktop settings", "err", err)
		return
	}
	defer conn.Close()
	obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	changes := make(chan *dbus.Signal, 16)
	conn.Signal(changes)
	err = conn.AddMatchSignalContext(ctx, dbus.WithMatchSender(obj.Destination()), dbus.WithMatchObjectPath(obj.Path()),
		dbus.WithMatchInterface(portal), dbus.WithMatchMember("SettingChanged"))
	if err != nil {
		slog.Warn("could not follow desktop settings", "err", err)
	}
	names := []string{kde + "General", kde + "Colors:Window", kde + "Colors:Header", kde + "Colors:View", kde + "Colors:Selection", gnome, appearance}
	read := func() {
		req, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		var settings desktopSettings
		if err := obj.CallWithContext(req, portal+".ReadAll", 0, names).Store(&settings); err != nil {
			slog.Warn("could not read desktop settings", "err", err)
		} else {
			apply(settings)
		}
	}
	read()
	var refresh <-chan time.Time
	for err == nil {
		select {
		case <-ctx.Done():
			return
		case <-refresh:
			read()
		case change := <-changes:
			if change == nil {
				return
			}
			var group, key string
			var value dbus.Variant
			if err := dbus.Store(change.Body, &group, &key, &value); err != nil {
				slog.Warn("could not read desktop setting change", "err", err)
				continue
			}
			if strings.HasPrefix(group, kde) || group == gnome && key == "font-name" ||
				group == appearance && key == "color-scheme" {
				refresh = time.After(60 * time.Millisecond)
			}
		}
	}
}

func (d desktopSettings) styleHeader() {
	bg := d.color("Header", "BackgroundNormal", s.Color{})
	fg := d.color("Header", "ForegroundNormal", s.Color{})
	if bg.IsSet() && fg.IsSet() {
		util.LogError("style header", mygo.Theme.SetGTKCSS(fmt.Sprintf(`window > headerbar { background: rgb(%d,%d,%d); color: rgb(%d,%d,%d); }
			window > headerbar label.title { color: inherit; }`, bg.R, bg.G, bg.B, fg.R, fg.G, fg.B)))
	}
}

func (d desktopSettings) font() (string, float32) {
	name, _ := d[kde+"General"]["font"].Value().(string)
	family, rest, ok := strings.Cut(name, ",")
	points, _, _ := strings.Cut(rest, ",")
	if !ok {
		family = ""
		spec, _ := d[gnome]["font-name"].Value().(string)
		if fields := strings.Fields(spec); len(fields) > 0 {
			points = fields[len(fields)-1]
		}
	}
	if pt, err := strconv.ParseFloat(points, 32); err == nil && pt >= 6 && pt <= 48 {
		return family, float32(pt * 96 / 72)
	}
	return family, 14
}

func (d desktopSettings) color(group, key string, fallback s.Color) s.Color {
	raw, _ := d[kde+"Colors:"+group][key].Value().(string)
	var r, g, b uint8
	if n, err := fmt.Sscanf(raw, "%d,%d,%d", &r, &g, &b); n == 3 && err == nil {
		return s.RGB(r, g, b)
	}
	return fallback
}

func baseTheme(dark bool) *ui.Theme {
	if dark {
		return ui.DarkTheme()
	}
	return ui.LightTheme()
}

func (d desktopSettings) palette(window uintptr, p ui.Preferences) *ui.Theme {
	bg := d.color("Window", "BackgroundNormal", s.Color{})
	fg := d.color("Window", "ForegroundNormal", s.Color{})
	var t *ui.Theme
	if bg.IsSet() && fg.IsSet() {
		t = baseTheme(luminance(bg) < luminance(fg))
		t.Background, t.Text = bg, fg
		t.Surface = d.color("View", "BackgroundNormal", t.Surface)
		t.TextMuted = d.color("Window", "ForegroundInactive", t.TextMuted)
		t.Danger = d.color("Window", "ForegroundNegative", t.Danger)
		t.Success = d.color("Window", "ForegroundPositive", t.Success)
		t.Warning = d.color("Window", "ForegroundNeutral", t.Warning)
	} else {
		t = gtkTheme(window)
		scheme, _ := d[appearance]["color-scheme"].Value().(uint32)
		if t == nil || (scheme != 0 && t.Dark != mygo.Theme.IsDark()) {
			t = baseTheme(mygo.Theme.IsDark())
		}
	}
	t.Border = t.Background.Mix(t.Text, 0.2)
	t.SurfaceHover = t.Background.Mix(t.Text, 0.1)
	t.TooltipDelay, t.Radius = -1, 8
	t.InactiveAccent = s.Color{}
	if !p.Accent.IsSet() {
		p.Accent = d.color("Selection", "BackgroundNormal", t.Accent)
	}
	p.TextScale = 1
	t = t.WithPreferences(p)
	t.AccentText = contrastingText(t.Accent)
	t.Focus = readable(t.Accent, t.Background, 4.5)
	t.BorderStrong = readable(t.Border, t.Background, 3)
	t.TextMuted = readable(t.TextMuted, t.Background, 4.5)
	t.Warning = readable(t.Warning, t.Background, 4.5)
	t.Success = readable(t.Success, t.Background, 4.5)
	t.Danger = readable(t.Danger, t.Background, 6)
	return t
}

func luminance(c s.Color) float64 {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

func contrastingText(bg s.Color) s.Color {
	if luminance(bg) > 0.179 {
		return s.RGB(0, 0, 0)
	}
	return s.RGB(255, 255, 255)
}

func readable(fg, bg s.Color, ratio float64) s.Color {
	base := luminance(bg) + 0.05
	target := contrastingText(bg)
	for i := range 20 {
		c := fg.Mix(target, float32(i)/20)
		l := luminance(c) + 0.05
		if max(l, base) >= ratio*min(l, base) {
			return c
		}
	}
	return target
}
