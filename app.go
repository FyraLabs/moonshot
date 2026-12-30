package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"moonshot/util"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/diskfs/go-diskfs/partition/gpt"
	"github.com/jaypipes/ghw"
	"github.com/ncw/directio"
)

type sourceFile struct {
	path     string
	info     os.FileInfo
	validGPT bool
}

var extensions = []string{"iso", "img", "raw"}

func inspectImage(path string) (*sourceFile, error) {
	if !slices.Contains(extensions, strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))) {
		return nil, errors.New("Choose an ISO, IMG or RAW file.")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return nil, errors.New("Choose a non-empty disk image.")
	}
	table, err := gpt.Read(file, 512, 512)
	slog.Info("read image", "path", path, "size", info.Size(), "gpt", err == nil && table != nil, "gptErr", err)
	return &sourceFile{path, info, err == nil && table != nil}, nil
}

type drive struct {
	name, model, busPath, serial string
	capacity                     uint64
	removable                    bool
}

func (d drive) fits(size int64) bool {
	return (uint64(size)+directio.BlockSize-1)/directio.BlockSize <= d.capacity/directio.BlockSize
}

func listDrives() ([]drive, error) {
	block, err := ghw.Block(ghw.WithDisablePartitions(), ghw.WithAlerter(log.Default()))
	if err != nil {
		return nil, util.LogError("list drives", err)
	}
	var drives []drive
	slog.Info("listed drives", "count", len(block.Disks))
	for _, disk := range block.Disks {
		slog.Debug("found drive", "name", disk.Name, "model", disk.Model, "size", disk.SizeBytes, "bus", disk.BusPath, "removable", disk.IsRemovable)
		drives = append(drives, drive{
			name: disk.Name, model: disk.Model, capacity: disk.SizeBytes,
			busPath: disk.BusPath, serial: disk.SerialNumber, removable: disk.IsRemovable,
		})
	}
	return drives, nil
}

func flashDrive(file *sourceFile, target drive, report func(transfer)) error {
	info, err := os.Stat(file.path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, file.info) || info.Size() != file.info.Size() || !info.ModTime().Equal(file.info.ModTime()) {
		return errors.New("The disk image changed. Select it again.")
	}
	drives, err := listDrives()
	if err != nil {
		return err
	}
	if !slices.Contains(drives, target) || !target.fits(info.Size()) {
		return errors.New("The selected drive changed or is no longer available. Select it again.")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	command := []string{exe, "flash"}
	if debugging {
		command = append(command, "--debug")
	}
	if target.removable {
		command = append(command, "--eject")
	}
	command = append(command, "--", file.path, util.GetDrivePath(target.name))
	cmd, cleanup, err := util.RunAsRoot(command)
	defer func() { util.LogError("clean up after flash helper", cleanup()) }()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	slog.Info("starting flash helper", "command", cmd.Args)
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		var update struct {
			transfer
			Log string
		}
		if err := json.Unmarshal(scanner.Bytes(), &update); err != nil {
			slog.Warn("unexpected output from flash helper", "output", scanner.Text(), "err", err)
		} else if update.Log != "" {
			io.WriteString(logOutput, update.Log)
		} else {
			report(update.transfer)
		}
	}
	if err := scanner.Err(); err != nil {
		util.LogError("read flash helper output", err)
		stdout.Close()
	}
	err = cmd.Wait()
	slog.Info("flash helper exited", "took", time.Since(start), "state", cmd.ProcessState, "stderr", stderr.String(), "err", err)
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return errors.New(msg)
		}
		return fmt.Errorf("flash helper: %w", err)
	}
	return scanner.Err()
}
