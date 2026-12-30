//go:build linux

package util

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ncw/directio"
)

func GetDrivePath(name string) string {
	return "/dev/" + name
}

func Eject(drivePath string) error {
	err := run(exec.Command("eject", drivePath))
	if err != nil {
		return err
	}

	return nil
}

func OpenDriveForFlash(drivePath string) (*os.File, error) {
	matches, err := filepath.Glob(drivePath + "*")
	if err != nil {
		return nil, LogError("find partitions", err)
	}

	for _, match := range matches {
		_ = run(exec.Command("umount", match))
	}

	drive, err := directio.OpenFile(drivePath, os.O_WRONLY|os.O_EXCL, 0666)
	if err != nil {
		return nil, LogError("open drive", err)
	}

	return drive, nil
}
