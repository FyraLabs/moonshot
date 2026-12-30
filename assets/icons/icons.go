package icons

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed *.svg
var files embed.FS

func load(name string) *ui.SVG {
	data, err := files.ReadFile(name + ".svg")
	if err != nil {
		panic(err)
	}
	return ui.MustParseSVG(data)
}

var (
	Settings = load("gear")
	Folder   = load("folder-open")
	Refresh  = load("refresh")
	File     = load("file")
	Drive    = load("hard-drive")
	Transfer = load("arrow-right")
	Warning  = load("triangle-warning")
	Success  = load("circle-check")
	Failure  = load("circle-xmark")
	Check    = load("check")
	Loader   = load("loader")
)
