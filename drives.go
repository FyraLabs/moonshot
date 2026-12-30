package main

import (
	"context"
	"fmt"
	"moonshot/assets/icons"
	"moonshot/pkg/components/alert"
	"moonshot/pkg/components/badge"
	"moonshot/pkg/components/button"
	"moonshot/pkg/components/checkbox"
	"moonshot/pkg/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d drive) label() string {
	if d.model == "" || d.model == "unknown" {
		return d.name
	}
	return d.model
}

func (w *wizard) selectDrive() {
	w.stepHeader("Select a drive")
	file := w.image.Peek()
	selected := ui.NewSignal(drive{})
	refresh := ui.NewSignal(0)
	ui.Row().Style(s.Gap(12)).Children(func() {
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			summaryRow(icons.File, file.info.Name(), size(uint64(file.info.Size())))
		})
		toolButton("Refresh", icons.Refresh, func() {
			selected.Set(drive{})
			refresh.Update(func(n int) int { return n + 1 })
		})
	})
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.DynamicOn(refresh.Get, func(generation int) {
			ui.Errored(func(err error, _ func()) {
				alert.Alert("Could not list drives", err.Error(), alert.Props{Variant: alert.Destructive})
			}, func() {
				ui.Loading(func() { subtitle("Looking for drives…") }, func() {
					drives := ui.NewAsync(func() int { return generation }, func(context.Context, int) ([]drive, error) { return listDrives() })
					ui.Dynamic(func() { driveOptions(drives.Get(), file.info.Size(), w.showAll, selected) })
				})
			})
		})
	})
	caption(icons.Warning, "Flashing erases all data on the selected drive.", warningColor)
	footer(func() {
		action("Back", button.Outline, func() { w.page.Set(imagePage) })
		ui.Spacer()
		action("Review selection", button.Default, func() {
			w.target = selected.Peek()
			w.page.Set(confirmPage)
		}).Disabled(func() bool { return selected.Get().name == "" })
	})
}

func driveOptions(list []drive, imageSize int64, showAll bool, selected *ui.Signal[drive]) {
	shown := 0
	ui.RadioGroup(func() {
		for _, d := range list {
			if !showAll && !d.removable {
				continue
			}
			shown++
			fits := d.fits(imageSize)
			driveOption(d, fits, selected)
		}
	}).Label("Destination drive")
	if shown == 0 {
		ui.Column().Style(s.MinHeight(s.Fill), s.Justify(s.Center), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("No drives found").Style(s.FontSize(20), s.FontWeight(600))
			subtitle("Connect a removable drive, then select Refresh.")
		})
	}
}

func driveOption(d drive, fits bool, selected *ui.Signal[drive]) {
	tk := theme.TokensOf()
	label := fmt.Sprintf("%s, %s, %s", d.label(), d.name, size(d.capacity))
	if !d.removable {
		label += ", internal drive"
	}
	if !fits {
		label += ", not enough space"
	}
	ui.Radio(selected, d, "").Disabled(!fits).Label(label).Style(
		s.Width(s.Fill), s.Padding(14), s.Gap(12), s.Radius(tk.Radius),
		s.BorderWidth(1), s.BorderColor(func() s.Color {
			if selected.Get() == d {
				return tk.Indicator()
			}
			return tk.Border
		}),
		s.Background(func() s.Color {
			if selected.Get() == d {
				return tk.Primary.Alpha(0.065)
			}
			return s.Transparent
		}),
		s.Hover(s.Background(tk.Muted)),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
			ui.Text(d.label()).Style(s.SingleLine(true), s.FontWeight(600), s.FontSize(16)).Tooltip(d.label())
			detail := d.name
			if d.removable {
				detail = "Removable  ·  " + d.name
			}
			subtitle(detail).Style(s.SingleLine(true))
		})
		if !d.removable {
			badge.Badge("Internal drive", badge.Props{Variant: badge.Destructive})
		}
		if !fits {
			badge.Badge("Not enough space", badge.Props{Variant: badge.Destructive})
		}
		ui.Text(size(d.capacity)).Style(s.FontWeight(500), s.NoShrink(true), s.FontFeatures("tnum"))
	})
}

func summaryRow(glyph *ui.SVG, value, detail string) {
	ui.Row().Style(s.MinWidth(0), s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Icon(glyph).Style(s.FontSize(18), s.TextColor(theme.TokensOf().MutedForeground), s.NoShrink(true))
		ui.Text(value).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(500), s.FontSize(15)).Tooltip(value)
		subtitle(detail).Style(s.NoShrink(true), s.FontFeatures("tnum"))
	})
}

func transferItem(glyph *ui.SVG, title, detail string, bg, border s.Color) {
	tk := theme.TokensOf()
	ui.Column().Style(s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center), s.Gap(5), s.Padding(12, 14),
		s.Background(bg), s.Radius(14), s.BorderColor(border), s.BorderWidth(1)).Children(func() {
		ui.Icon(glyph).Style(s.FontSize(40), s.TextColor(tk.Indicator()), s.MarginBottom(6))
		ui.Text(title).Style(s.MaxWidth(s.Fill), s.SingleLine(true), s.FontSize(16), s.FontWeight(600)).Tooltip(title)
		subtitle(detail).Style(s.MaxWidth(s.Fill), s.SingleLine(true), s.FontFeatures("tnum")).Tooltip(detail)
	})
}

func (w *wizard) transferCards() {
	file, d := w.image.Peek(), w.target
	tk := theme.TokensOf()
	ui.Row().Style(s.Grow(1), s.MaxHeight(190), s.Columns(s.Repeat(2, s.Fr(1))),
		s.Rows(s.Tracks(s.Fr(1))), s.Align(s.Stretch), s.Gap(16)).Children(func() {
		transferItem(icons.File, file.info.Name(), "Image  ·  "+size(uint64(file.info.Size())), tk.Muted.Alpha(.6), tk.Border)
		transferItem(icons.Drive, d.label(), d.name+"  ·  "+size(d.capacity), tk.Primary.Alpha(.065), tk.Primary.Alpha(.24))
		ui.Box().Style(s.Position(s.Absolute), s.Left(s.Percent(50)), s.Top(s.Percent(50)),
			s.MarginStart(-18), s.MarginTop(-18), s.Width(36), s.Height(36), s.Radius(18),
			s.BorderColor(tk.Border), s.BorderWidth(1), s.Background(tk.Background), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Icon(icons.Transfer).Style(s.FontSize(20), s.TextColor(tk.Indicator()))
		})
	})
}

func (w *wizard) confirm() {
	w.stepHeader("Review your selection")
	d := w.target
	acknowledged := ui.NewSignal(false)
	ui.Column().Style(s.Grow(1), s.Gap(18), s.Justify(s.Center)).Children(func() {
		w.transferCards()
		if !d.removable {
			caption(icons.Warning, "Erasing this internal drive may remove your operating system.", theme.TokensOf().Destructive)
		}
		warning := "I understand that all data on " + d.name + " will be erased."
		checkbox.With(acknowledged, checkbox.LabelProps{
			Label: warning, Description: "This cannot be undone. Back up any files you want to keep.",
		}, checkbox.Props{Title: warning})
	})
	footer(func() {
		action("Back", button.Outline, func() { w.page.Set(drivesPage) })
		ui.Spacer()
		action("Erase and flash", button.Destructive, w.startFlash).Disabled(func() bool { return !acknowledged.Get() })
	})
}
