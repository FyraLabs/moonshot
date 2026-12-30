package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const minWidth, minHeight = 540, 430

func main() {
	if len(os.Args) > 1 && os.Args[1] == "flash" {
		if err := flash(); err != nil {
			log.Fatal(err)
		}
		return
	}

	mygo.App.SetName("Moonshot")
	mygo.App.WhenReady(func() {
		app := &wizard{page: ui.NewSignal(imagePage)}
		win := mygo.NewWindow(mygo.WindowOptions{
			Title: "Moonshot", Width: 680, Height: 440, MinWidth: minWidth, MinHeight: minHeight,
			Content: ui.View(app.view),
		})
		win.OnClose(func(e *mygo.CloseEvent) {
			if app.running {
				e.PreventDefault()
			}
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
