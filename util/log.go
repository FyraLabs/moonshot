package util

import (
	"context"
	"log/slog"
	"os/exec"
	"strings"
	"time"
)

func LogError(doing string, err error, args ...any) error {
	if err != nil {
		slog.Error(doing, append(args, "err", err)...)
	}
	return err
}

func run(cmd *exec.Cmd) error {
	start := time.Now()
	out, err := cmd.CombinedOutput()
	level := slog.LevelDebug
	if err != nil {
		level = slog.LevelWarn
	}
	slog.Log(context.Background(), level, "ran command", "command", cmd.Args, "took", time.Since(start), "output", strings.TrimSpace(string(out)), "err", err)
	return err
}
