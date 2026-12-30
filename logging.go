package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/egoist/mygo"
)

const logName = "moonshot.log"

var debugging = slices.ContainsFunc(os.Args[1:], func(arg string) bool { return arg == "-debug" || arg == "--debug" })

var logOutput io.Writer = os.Stderr

var logFile *os.File

func startLog() {
	if !debugging {
		slog.SetLogLoggerLevel(slog.LevelWarn)
		return
	}
	file, err := openLog()
	if file != nil {
		logFile = file
		logOutput = io.MultiWriter(file, os.Stderr)
	}
	useLogOutput(logOutput)
	if err != nil {
		slog.Warn("could not create a log file next to the executable", "err", err)
	}
	logCrashes()
	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		version = info.Main.Version
	}
	slog.Info("Moonshot started", "version", version, "os", runtime.GOOS, "arch", runtime.GOARCH, "args", os.Args)
}

func useLogOutput(w io.Writer) {
	slog.SetDefault(slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelDebug})).With("pid", os.Getpid()))
}

func openLog() (*os.File, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(exe)
	if bundle, ok := strings.CutSuffix(dir, ".app/Contents/MacOS"); ok {
		dir = filepath.Dir(bundle)
	}
	file, err := appendTo(dir)
	if err == nil {
		return file, nil
	}
	dir, pathErr := mygo.App.Path(mygo.PathLogs)
	if pathErr != nil {
		return nil, fmt.Errorf("%w; %w", err, pathErr)
	}
	file, fallbackErr := appendTo(dir)
	if fallbackErr != nil {
		return nil, fmt.Errorf("%w; %w", err, fallbackErr)
	}
	fmt.Fprintln(os.Stderr, "Logging to", file.Name())
	return file, err
}

func appendTo(dir string) (*os.File, error) {
	return os.OpenFile(filepath.Join(dir, logName), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
}

func logCrashes() {
	if logFile == nil {
		return
	}
	if err := debug.SetCrashOutput(logFile, debug.CrashOptions{}); err != nil {
		slog.Warn("could not send crashes to the log", "err", err)
	}
}

type helperLog struct{ out *json.Encoder }

func (l helperLog) Write(line []byte) (int, error) {
	if err := l.out.Encode(struct{ Log string }{string(line)}); err != nil {
		return 0, err
	}
	return len(line), nil
}

func startHelperLog(enabled bool, out *json.Encoder) {
	if enabled {
		useLogOutput(helperLog{out})
	} else {
		slog.SetDefault(slog.New(slog.DiscardHandler))
	}
}
