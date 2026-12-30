package main

import (
	"log/slog"

	"github.com/ebitengine/purego"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func gtkTheme(window uintptr) *ui.Theme {
	if window == 0 {
		return nil
	}
	gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_LAZY)
	if err != nil {
		slog.Warn("could not load GTK colors", "err", err)
		return nil
	}
	defer purego.Dlclose(gtk)

	var styleContext func(uintptr) uintptr
	var lookup func(uintptr, string, *[4]float32) int32
	purego.RegisterLibFunc(&styleContext, gtk, "gtk_widget_get_style_context")
	purego.RegisterLibFunc(&lookup, gtk, "gtk_style_context_lookup_color")
	ctx := styleContext(window)
	color := func(fallback s.Color, names ...string) s.Color {
		var rgba [4]float32
		for _, name := range names {
			if lookup(ctx, name, &rgba) != 0 && rgba[3] > 0 {
				channel := func(f float32) uint8 { return uint8(max(0, min(1, f))*255 + 0.5) }
				return s.RGB(channel(rgba[0]), channel(rgba[1]), channel(rgba[2]))
			}
		}
		return fallback
	}
	bg := color(s.Color{}, "window_bg_color", "theme_bg_color")
	fg := color(s.Color{}, "window_fg_color", "theme_fg_color")
	if !bg.IsSet() || !fg.IsSet() {
		return nil
	}
	t := baseTheme(luminance(bg) < luminance(fg))
	t.Background, t.Text = bg, fg
	t.Surface = color(t.Surface, "view_bg_color", "theme_base_color")
	t.Accent = color(t.Accent, "accent_bg_color", "theme_selected_bg_color")
	t.Success = color(t.Success, "success_color")
	t.Warning = color(t.Warning, "warning_color")
	t.Danger = color(t.Danger, "error_color")
	return t
}
