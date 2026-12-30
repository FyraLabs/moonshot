package main

import (
	"fmt"
	"log/slog"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"moonshot/assets/icons"
	"moonshot/pkg/components/button"
	"moonshot/pkg/components/progress"
	"moonshot/pkg/theme"
	"moonshot/util"
)

type flashResult struct {
	title, body string
	failed      bool
}

func (w *wizard) startFlash() {
	if w.running || w.page.Peek() != confirmPage {
		return
	}
	c, file, target := ui.Current(), w.image.Peek(), w.target
	w.running = true
	w.status = ui.NewSignal(transfer{Stage: "Preparing"})
	w.result = ui.NewSignal(flashResult{})
	w.page.Set(progressPage)
	slog.Info("flashing", "image", file.path, "size", file.info.Size(), "drive", target.name, "model", target.model, "capacity", target.capacity, "removable", target.removable)
	go func() {
		err := flashDrive(file, target, func(t transfer) {
			c.Post(func() { w.status.Set(t) })
		})
		title, body := "Flash complete", "The image was written and verified."
		util.LogError("flash", err, "image", file.path, "drive", target.name)
		if err != nil {
			title, body = "Flash failed", err.Error()
		}
		c.Post(func() {
			w.running = false
			w.result.Set(flashResult{title, body, err != nil})
		})
		if mygo.NotificationsSupported() {
			util.LogError("show notification", mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body}).Show())
		}
	}()
}

func (r flashResult) color() s.Color {
	switch {
	case r.failed:
		return theme.TokensOf().Destructive
	case r.title != "":
		return successColor
	default:
		return theme.TokensOf().Indicator()
	}
}

func (w *wizard) transferDetails(result flashResult) {
	total := w.image.Peek().info.Size()
	color := result.color()
	ui.Dynamic(func() {
		t := w.status.Get()
		stage := t.Stage
		percent := min(100, 100*float64(t.Written)/float64(total))
		detail := size(uint64(t.Written)) + " of " + size(uint64(total))
		if result.title != "" {
			stage = result.title
			if !result.failed {
				percent = 100
				detail = size(uint64(total)) + " written and verified"
			}
		}
		ui.Column().Style(s.Gap(8), s.FontFeatures("tnum"), s.NoShrink(true)).Children(func() {
			ui.Row().Style(s.FontSize(21), s.FontWeight(600)).Children(func() {
				ui.Text(stage)
				ui.Spacer()
				ui.Text(fmt.Sprintf("%d%%", int(percent))).Style(s.TextColor(color), s.FontSize(23))
			})
			progress.Colored(percent, color).Style(s.Height(10), s.Width(s.Fill)).Label(stage)
			ui.Row().Style(s.TextColor(theme.TokensOf().MutedForeground)).Children(func() {
				ui.Text(detail)
				if result.title == "" && t.Rate > 0 {
					ui.Spacer()
					ui.Text(size(uint64(t.Rate)) + "/s")
				}
			})
		})
	})
}

func (w *wizard) progress() {
	ui.Dynamic(func() {
		result := w.result.Get()
		w.stepHeader("")
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Justify(s.Center), s.Gap(18)).Children(func() {
			w.transferCards()
			w.transferDetails(result)
		})
		w.transferFooter(result)
	})
}

func (w *wizard) transferFooter(result flashResult) {
	tk := theme.TokensOf()
	ui.Row().Style(s.BorderWidth(1, 0, 0, 0), s.BorderColor(tk.Border), s.PaddingTop(12),
		s.Gap(8), s.NoShrink(true)).Children(func() {
		switch {
		case result.failed:
			ui.Icon(icons.Failure).Style(s.TextColor(tk.Destructive), s.FontSize(18), s.NoShrink(true))
			ui.ScrollView().Style(s.Grow(1), s.MinWidth(0), s.MaxHeight(40)).Children(func() {
				ui.Text(result.body).Style(s.TextColor(tk.Destructive), s.FontSize(13)).Tooltip(result.body)
			})
		case result.title != "":
			ui.Icon(icons.Success).Style(s.TextColor(successColor), s.FontSize(18))
			subtitle("The drive is ready.").Style(s.Grow(1))
		default:
			ui.Icon(icons.Warning).Style(s.TextColor(warningColor), s.FontSize(18), s.NoShrink(true))
			ui.Text(func() string {
				if w.status.Get().Stage == "Verifying" {
					return "Keep the drive connected while Moonshot checks it."
				}
				return "Keep the drive connected until verification finishes."
			}).Style(s.TextColor(tk.MutedForeground), s.FontSize(13), s.Grow(1), s.MinWidth(0))
			supportMenu()
			return
		}
		action("Finish", button.Default, func() {
			w.image.Set(nil)
			w.target = drive{}
			w.page.Set(imagePage)
		})
	})
}

func supportMenu() {
	button.Button("Support Fyra Labs", button.ButtonProps{Variant: button.Ghost, Size: button.SizeLG}).Style(s.NoShrink(true), s.TextColor(theme.TokensOf().MutedForeground), s.PaddingEnd(0)).Menu(func(m *ui.Menu) {
		for _, link := range []struct{ label, url string }{
			{"About Fyra Labs", "https://fyralabs.com"},
			{"Discord", "https://fyralabs.com/discord"},
			{"GitHub", "https://github.com/fyralabs/moonshot"},
			{"GitHub Sponsors", "https://github.com/sponsors/fyralabs"},
			{"Ko-fi", "https://ko-fi.com/fyralabs"},
			{"Liberapay", "https://liberapay.com/fyra"},
		} {
			m.Item(link.label).OnClick(func() {
				go func() { util.LogError("open link", mygo.Shell.OpenExternal(link.url), "url", link.url) }()
			})
		}
	})
}
