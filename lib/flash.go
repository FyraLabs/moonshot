package lib

import (
	"errors"
	"hash"
	"hash/crc64"
	"io"
	"log/slog"
	"moonshot/util"
	"os"
	"syscall"

	"github.com/ncw/directio"
)

func Flash(filePath string, drivePath string, progress io.Writer) (hash.Hash64, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, util.LogError("open image", err)
	}
	defer file.Close()

	slog.Info("opening drive for writing", "drive", drivePath)
	drive, err := util.OpenDriveForFlash(drivePath)
	if err != nil {
		return nil, util.LogError("open drive for writing", err, "drive", drivePath)
	}
	defer drive.Close()

	block := directio.AlignedBlock(directio.BlockSize * 256)

	hash := crc64.New(crc64.MakeTable(crc64.ISO))
	auxWriter := io.MultiWriter(hash, progress)
	written := int64(0)
	slog.Info("writing image", "image", filePath, "drive", drivePath)

	for {
		readN, err := io.ReadFull(file, block)
		if err == io.EOF {
			break
		} else if err != nil && err != io.ErrUnexpectedEOF {
			return nil, util.LogError("read image", err, "offset", written)
		}

		if readN < len(block) {
			clear(block[readN:])
		}

		// If we read a partial block, we should round down to the minimum required block size to handle an edge case where the end of the disk is smaller than our default buffer size
		writeSize := readN
		if readN%directio.BlockSize != 0 {
			writeSize = ((readN / directio.BlockSize) + 1) * directio.BlockSize
		}

		// We must write the full block to the drive, whereas the hash and progress only get the valid data
		_, err = drive.Write(block[:writeSize])
		if err != nil {
			return nil, util.LogError("write to drive", err, "offset", written, "size", writeSize)
		}
		written += int64(writeSize)

		_, err = auxWriter.Write(block[:readN])
		if err != nil {
			return nil, util.LogError("report progress", err)
		}
	}

	// On macOS, sync on a rdisk can return ENOTTY, which should be ignored
	err = drive.Sync()
	if !errors.Is(err, syscall.ENOTTY) && err != nil {
		return nil, util.LogError("sync drive", err)
	}
	slog.Info("wrote image", "bytes", written)

	return hash, nil
}

func Verify(hash hash.Hash64, size uint64, drivePath string, progress io.Writer) (bool, error) {
	slog.Info("verifying drive", "drive", drivePath, "size", size)
	drive, err := directio.OpenFile(drivePath, os.O_RDONLY, 0666)
	if err != nil {
		return false, util.LogError("open drive for verifying", err)
	}
	defer drive.Close()

	block := directio.AlignedBlock(directio.BlockSize * 256)

	diskHash := crc64.New(crc64.MakeTable(crc64.ISO))
	writer := io.MultiWriter(diskHash, progress)

	readCount := uint64(0)

	for {
		readN, err := io.ReadFull(drive, block)
		if err == io.EOF {
			break
		} else if err != nil && err != io.ErrUnexpectedEOF {
			return false, util.LogError("read from drive", err, "offset", readCount)
		}

		readCount += uint64(readN)
		if readCount > size {
			readN -= int(readCount - size)
		}

		_, err = writer.Write(block[:readN])
		if err != nil {
			return false, util.LogError("report progress", err)
		}

		if readCount >= size {
			break
		}
	}

	if readCount < size || diskHash.Sum64() != hash.Sum64() {
		slog.Error("drive does not match image", "read", readCount, "size", size, "driveHash", diskHash.Sum64(), "imageHash", hash.Sum64())
		return false, nil
	}

	return true, nil
}
