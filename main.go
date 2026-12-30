package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"moonshot/util"
)

const minWidth, minHeight = 540, 430

func main() {
	if len(os.Args) > 1 && os.Args[1] == "flash" {
		if err := runHelper(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	mygo.App.SetName("Moonshot")
	startLog()
	mygo.App.WhenReady(func() {
		logCrashes()
		app := &wizard{page: ui.NewSignal(imagePage)}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title: "Moonshot", Width: 680, Height: 440, MinWidth: minWidth, MinHeight: minHeight,
			Content: ui.View(app.view),
		})
		win.OnClose(func(e *mygo.CloseEvent) {
			if app.running {
				slog.Info("kept the window open during a flash")
				e.PreventDefault()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		util.LogError("run app", err)
		os.Exit(1)
	}
	slog.Info("Moonshot quit")
}
