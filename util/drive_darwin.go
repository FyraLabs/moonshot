//go:build darwin

package util

import (
	"errors"
	"os"
	"os/exec"

	"github.com/ncw/directio"
)

func GetDrivePath(name string) string {
	return "/dev/r" + name
}

func Eject(drivePath string) error {
	err := run(exec.Command("diskutil", "eject", drivePath))
	var exitErr *exec.ExitError
	if err != nil && errors.As(err, &exitErr) {
		err := run(exec.Command("diskutil", "eject", "force", drivePath))
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	return nil
}

func OpenDriveForFlash(drivePath string) (*os.File, error) {
	cmd := exec.Command("diskutil", "unmountDisk", drivePath)
	if err := run(cmd); err != nil {
		return nil, err
	}

	drive, err := directio.OpenFile(drivePath, os.O_WRONLY, 0666)
	if err != nil {
		return nil, LogError("open drive", err)
	}

	return drive, err
}
