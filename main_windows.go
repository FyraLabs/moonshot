package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const relayFlag = "--relay"

type relayResult struct {
	Done  bool
	Error string
}

func runHelper(args []string) error {
	if len(args) > 1 && args[0] == relayFlag {
		return flashOverRelay(args[1], args[2:])
	}
	if windows.GetCurrentProcessToken().IsElevated() {
		return flash(args, os.Stdout)
	}
	return relayElevated(args)
}

func relayElevated(args []string) error {
	dir, err := os.MkdirTemp("", "moonshot")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	socket := filepath.Join(dir, "s")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		return err
	}
	defer listener.Close()

	if err := runElevated(append([]string{"flash", relayFlag, socket}, args...)); err != nil {
		return err
	}
	listener.SetDeadline(time.Now().Add(30 * time.Second))
	conn, err := listener.Accept()
	if err != nil {
		return fmt.Errorf("flash helper did not start: %w", err)
	}
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		var result relayResult
		json.Unmarshal(scanner.Bytes(), &result)
		if result.Error != "" {
			return errors.New(result.Error)
		}
		if result.Done {
			return nil
		}
		if _, err := fmt.Println(scanner.Text()); err != nil {
			return err
		}
	}
	return errors.New("flash helper stopped unexpectedly")
}

func flashOverRelay(socket string, args []string) (err error) {
	conn, err := net.Dial("unix", socket)
	if err != nil {
		return err
	}
	defer conn.Close()
	defer func() {
		if r := recover(); r != nil {
			slog.Error("flash helper crashed", "panic", r, "stack", string(debug.Stack()))
			err = fmt.Errorf("flash helper crashed: %v", r)
		}
		result := relayResult{Done: err == nil}
		if err != nil {
			result.Error = err.Error()
		}
		json.NewEncoder(conn).Encode(result)
		io.Copy(io.Discard, conn)
	}()
	return flash(args, conn)
}

func runElevated(args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	escaped := make([]string, len(args))
	for i, arg := range args {
		escaped[i] = syscall.EscapeArg(arg)
	}
	parameters, err := windows.UTF16PtrFromString(strings.Join(escaped, " "))
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	return windows.ShellExecute(windows.Handle(windows.GetForegroundWindow()), verb, file, parameters, nil, windows.SW_HIDE)
}
