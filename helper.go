package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"moonshot/lib"
	"moonshot/util"
	"os"
	"time"
)

type transfer struct {
	Stage   string
	Written int64
	Rate    int64
}

type reporter struct {
	transfer
	out      *json.Encoder
	size     int64
	last     time.Time
	previous int64
}

func (r *reporter) Write(b []byte) (int, error) {
	r.Written += int64(len(b))
	elapsed := time.Since(r.last)
	if elapsed >= 100*time.Millisecond || r.Written == r.size {
		r.Rate = int64(float64(r.Written-r.previous) / elapsed.Seconds())
		if err := r.out.Encode(r.transfer); err != nil {
			return 0, err
		}
		r.last, r.previous = time.Now(), r.Written
	}
	return len(b), nil
}

func flash(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("flash", flag.ContinueOnError)
	eject := fs.Bool("eject", false, "Eject drive after flashing")
	debug := fs.Bool("debug", false, "Send logs to stdout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	out := json.NewEncoder(stdout)
	startHelperLog(*debug, out)
	slog.Info("flash helper started", "args", args)
	if fs.NArg() != 2 {
		return errors.New("expected an image and a drive")
	}
	filePath, drivePath := fs.Arg(0), fs.Arg(1)
	stat, err := os.Stat(filePath)
	if err != nil {
		return util.LogError("check image", err)
	}
	if !stat.Mode().IsRegular() || stat.Size() == 0 {
		return errors.New("expected a non-empty disk image")
	}

	progress := func(stage string) *reporter {
		return &reporter{transfer: transfer{Stage: stage}, out: out, size: stat.Size(), last: time.Now()}
	}
	hash, err := lib.Flash(filePath, drivePath, progress("Flashing"))
	if err != nil {
		return err
	}
	ok, err := lib.Verify(hash, uint64(stat.Size()), drivePath, progress("Verifying"))
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("verification failed: drive contents do not match the image")
	}
	slog.Info("verified drive")
	if *eject {
		if err := util.LogError("eject drive", util.Eject(drivePath), "drive", drivePath); err != nil {
			return fmt.Errorf("image verified, but could not eject drive: %w", err)
		}
	}
	return nil
}
