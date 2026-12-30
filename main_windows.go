package main

import (
	"log"
	"os"

	"golang.org/x/sys/windows"
)

func init() {
	if windows.GetCurrentProcessToken().IsElevated() || (len(os.Args) > 1 && os.Args[1] == "flash") {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	path, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		log.Fatal(err)
	}
	if err := windows.ShellExecute(0, verb, path, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}
