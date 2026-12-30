package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"moonshot/assets/icons"
	"moonshot/pkg/components/alert"
	"moonshot/pkg/components/button"
	"moonshot/pkg/components/checkbox"
	"moonshot/pkg/theme"
	"moonshot/util"
)

//go:embed build/appicon.png
var iconPNG []byte

type page int

const (
	imagePage page = iota
	drivesPage
	confirmPage
	progressPage
	settingsPage
)

type wizard struct {
	page         *ui.Signal[page]
	image        *ui.Signal[*sourceFile]
	target       drive
	running      bool
	status       *ui.Signal[transfer]
	result       *ui.Signal[flashResult]
	showAll      bool
	settingsPath string
	icon         *ui.Bitmap
}

func (w *wizard) view() {
	applyAppearance()
	w.image = ui.NewSignal[*sourceFile](nil)
	var err error
	w.icon, err = ui.DecodeBitmap(iconPNG)
	util.LogError("decode icon", err)
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		w.settingsPath = filepath.Join(dir, "show-all-drives")
		data, err := os.ReadFile(w.settingsPath)
		if !errors.Is(err, fs.ErrNotExist) {
			util.LogError("read settings", err)
		}
		w.showAll = string(data) == "true"
		slog.Info("loaded settings", "path", w.settingsPath, "showAllDrives", w.showAll)
	} else {
		util.LogError("find settings directory", err)
	}

	tk := theme.TokensOf()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Background(tk.Background), s.TextColor(tk.Foreground)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(800), s.Grow(1), s.Padding(20, 26, 22, 26), s.Gap(20)).Children(func() {
			ui.DynamicOn(w.page.Get, func(p page) {
				slog.Debug("showing page", "page", p)
				switch p {
				case imagePage:
					w.selectImage()
				case drivesPage:
					w.selectDrive()
				case confirmPage:
					w.confirm()
				case progressPage:
					w.progress()
				case settingsPage:
					w.settings()
				}
			})
		})
	})
}

func size(n uint64) string {
	if n < 1000 {
		return fmt.Sprintf("%d B", n)
	}
	v := float64(n)
	for _, unit := range []string{"kB", "MB", "GB", "TB", "PB", "EB"} {
		v /= 1000
		if v < 1000 {
			return fmt.Sprintf("%.3g %s", v, unit)
		}
	}
	return fmt.Sprintf("%d B", n)
}

func subtitle(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
}

func (w *wizard) stepHeader(title string) {
	const steps = int(progressPage) + 1
	current := int(w.page.Peek())
	tk := theme.TokensOf()
	ui.Row().Style(s.Gap(12), s.NoShrink(true)).Children(func() {
		ui.Image(w.icon).Style(s.Width(44), s.Height(44), s.MarginStart(-4), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(9)).Children(func() {
			ui.Row().Style(s.Columns(s.Repeat(steps, s.Fr(1))), s.Gap(8)).Role(ui.RoleProgress).
				Label(fmt.Sprintf("Step %d of %d", current+1, steps)).
				Range(0, float64(steps), float64(current+1)).Children(func() {
				for i := range steps {
					last := current == int(progressPage) && i == current
					color := tk.Indicator()
					if last {
						color = w.result.Peek().color()
					}
					stepSegment(i <= current, last && w.running, color)
				}
			})
			if title != "" {
				ui.Text(title).Style(s.FontSize(17), s.FontWeight(600), s.TextColor(tk.Foreground))
			}
		})
	})
}

func action(label string, variant button.Variant, click func()) ui.Element {
	b := button.Button(label, button.ButtonProps{Variant: variant, Size: button.SizeLG}).Style(s.MinWidth(104), s.PaddingX(16)).OnClick(click)
	if variant == button.Default {
		tk := theme.TokensOf()
		b.DimDisabled(false).Style(s.Disabled(s.Background(tk.Muted), s.TextColor(tk.MutedForeground)))
	}
	return b
}

func footer(content func()) {
	ui.Row().Style(s.Gap(10), s.NoShrink(true)).Children(content)
}

func (w *wizard) settings() {
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Text("Settings").Style(s.FontSize(22), s.FontWeight(600))
		subtitle("Choose which drives Moonshot can display.")
	})
	all := ui.NewSignal(w.showAll)
	failure := ui.NewSignal("")
	checkbox.With(all, checkbox.LabelProps{
		Label:       "Show all drives",
		Description: "Include internal drives in the list of destinations.",
		Card:        true,
	}, checkbox.Props{Title: "Show all drives"})
	ui.Show(all, func() {
		caption(icons.Warning, "Flashing an internal drive can erase your operating system and files.", warningColor)
	})
	ui.Dynamic(func() {
		if msg := failure.Get(); msg != "" {
			alert.Alert("Could not save settings", msg, alert.Props{Variant: alert.Destructive})
		}
	})
	ui.Spacer()
	footer(func() {
		action("Cancel", button.Outline, func() { w.page.Set(imagePage) })
		ui.Spacer()
		action("Save settings", button.Default, func() {
			if err := util.LogError("save settings", os.WriteFile(w.settingsPath, []byte(strconv.FormatBool(all.Peek())), 0600)); err != nil {
				failure.Set(err.Error())
				return
			}
			w.showAll = all.Peek()
			w.page.Set(imagePage)
		})
	})
}

func (w *wizard) selectImage() {
	w.stepHeader("Select an image")
	busy := ui.NewSignal(false)
	failure := ui.NewSignal("")
	over := ui.NewSignal(false)
	c, win := ui.Current(), mygo.CurrentWindow()
	choose := func(paths []string) {
		if busy.Peek() {
			return
		}
		busy.Set(true)
		failure.Set("")
		go func() {
			var err error
			if len(paths) == 0 {
				paths, err = mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent: win, Title: "Select disk image", Filters: []mygo.FileFilter{{Name: "Disk images", Extensions: extensions}},
				})
				util.LogError("show file dialog", err)
			}
			var file *sourceFile
			if err == nil && len(paths) > 0 {
				file, err = inspectImage(paths[0])
				util.LogError("open image", err, "path", paths[0])
			}
			c.Post(func() {
				busy.Set(false)
				if err != nil {
					failure.Set(err.Error())
				} else if file != nil {
					w.image.Set(file)
				}
			})
		}()
	}
	tk := theme.TokensOf()
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(14)).Children(func() {
		ui.Dynamic(func() {
			if msg := failure.Get(); msg != "" {
				ui.ScrollView().Style(s.MaxHeight(76)).Children(func() {
					alert.Alert("Could not open image", msg, alert.Props{Variant: alert.Destructive, Icon: icons.Failure})
				})
			} else if file := w.image.Get(); file != nil && !file.validGPT {
				caption(icons.Warning, "No GPT partition table found. This image may not boot on your device.", warningColor)
			}
		})
		ui.Column().Style(s.Grow(1), s.Gap(14), s.Align(s.Center), s.Justify(s.Center), s.Padding(16),
			s.BorderWidth(1), s.Radius(16),
			s.Dynamic(func() s.Attr {
				if w.image.Get() == nil {
					return s.Of(s.BorderStyle(s.Dashed), s.Cursor(s.CursorPointer), s.Hover(s.BorderColor(tk.Indicator())))
				}
				return s.Attr{}
			}),
			s.BorderColor(func() s.Color {
				if over.Get() {
					return tk.Indicator()
				}
				if w.image.Get() != nil {
					return tk.Border
				}
				return tk.Indicator().Alpha(0.40)
			}),
			s.Background(func() s.Color {
				if over.Get() {
					return tk.Primary.Alpha(0.09)
				}
				return tk.Muted.Alpha(0.46)
			}),
		).OnFileDragOver(over.Set).OnFileDrop(choose).OnClick(func() {
			if w.image.Peek() == nil {
				choose(nil)
			}
		}).Children(func() {
			ui.Dynamic(func() {
				if busy.Get() {
					button.Button("Opening image…", button.ButtonProps{Variant: button.Ghost, Spinner: true, Disabled: true})
					return
				}
				if file := w.image.Get(); file != nil {
					ui.Column().Style(s.Align(s.Center), s.Gap(4), s.MaxWidth(s.Fill)).Children(func() {
						ui.Text(file.info.Name()).Style(s.MaxWidth(s.Fill), s.SingleLine(true), s.FontSize(20), s.FontWeight(600)).Tooltip(file.path)
						folder := filepath.Dir(file.path)
						subtitle(size(uint64(file.info.Size()))+"   ·   "+filepath.Base(folder)).Style(s.MaxWidth(s.Fill), s.SingleLine(true)).Tooltip(folder)
					})
					ui.Row().Style(s.Gap(6)).Children(func() {
						button.Button("Change image", button.ButtonProps{Variant: button.Outline, Size: button.SizeSM}).OnClick(func() { choose(nil) })
						button.Button("Clear", button.ButtonProps{Variant: button.Ghost, Size: button.SizeSM}).OnClick(func() { w.image.Set(nil); failure.Set("") })
					})
					return
				}
				ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Text(func() string {
						if over.Get() {
							return "Release to open the image"
						}
						return "Drop a disk image here"
					}).Style(s.FontSize(22), s.FontWeight(600))
					subtitle("ISO, IMG or RAW files")
				})
				button.Button("Browse files", button.ButtonProps{Icon: icons.Folder, Size: button.SizeLG}).Style(s.PaddingEnd(16), s.PaddingStart(12)).OnClick(func() { choose(nil) })
			})
		})
	})
	footer(func() {
		toolButton("Settings", icons.Settings, func() { w.page.Set(settingsPage) }).Disabled(busy)
		ui.Spacer()
		action("Choose drive", button.Default, func() { w.page.Set(drivesPage) }).Disabled(func() bool { return busy.Get() || w.image.Get() == nil || failure.Get() != "" })
	})
}
