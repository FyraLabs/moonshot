//go:build !windows

package main

import "os"

func runHelper(args []string) error { return flash(args, os.Stdout) }
