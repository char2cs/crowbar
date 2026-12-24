package content

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

const maxReadBytes = 25 << 20

func Read(
	repoPath string,
	filePath string,
) (
	model.FileContent,
	error,
) {
	full, err := safepath.Resolve(repoPath, filePath)
	if err != nil {
		return model.FileContent{}, fmt.Errorf("content: read %s: %w", filePath, err)
	}
	fc, err := readFile(full)
	if err != nil {
		return model.FileContent{}, fmt.Errorf("content: read %s: %w", filePath, err)
	}
	return fc, nil
}

func ReadAbs(
	abs string,
) (
	model.FileContent,
	error,
) {
	if err := requireAbs(abs); err != nil {
		return model.FileContent{}, fmt.Errorf("content: read %s: %w", abs, err)
	}
	fc, err := readFile(abs)
	if err != nil {
		return model.FileContent{}, fmt.Errorf("content: read %s: %w", abs, err)
	}
	return fc, nil
}

func readFile(
	full string,
) (
	model.FileContent,
	error,
) {
	if err := checkSize(full); err != nil {
		return model.FileContent{}, err
	}
	data, err := readCapped(full)
	if err != nil {
		return model.FileContent{}, err
	}
	fc := encodeFile(data)
	fc.Version = versionOf(data)
	return fc, nil
}

func versionOf(
	data []byte,
) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func diskVersion(
	full string,
) (
	string,
	error,
) {
	info, err := os.Stat(full)
	if err != nil {
		return "", vanished(err)
	}
	if !info.Mode().IsRegular() {
		return "", safepath.ErrDocumentChanged
	}
	f, err := os.Open(filepath.Clean(full))
	if err != nil {
		return "", vanished(err)
	}
	sum := sha256.New()
	_, err = io.Copy(sum, f)
	if err := errors.Join(err, f.Close()); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func vanished(
	err error,
) error {
	isGone := errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
	if isGone {
		return safepath.ErrDocumentChanged
	}
	return err
}

func checkSize(
	full string,
) error {
	info, err := os.Stat(full)
	if err != nil {
		return err
	}
	if info.Size() > maxReadBytes {
		return safepath.ErrFileTooLarge
	}
	return nil
}

func readCapped(
	full string,
) (
	data []byte,
	err error,
) {
	f, err := os.Open(filepath.Clean(full))
	if err != nil {
		return nil, err
	}
	data, err = io.ReadAll(io.LimitReader(f, maxReadBytes+1))
	if err := errors.Join(err, f.Close()); err != nil {
		return nil, err
	}
	if int64(len(data)) > maxReadBytes {
		return nil, safepath.ErrFileTooLarge
	}
	return data, nil
}

func encodeFile(
	data []byte,
) model.FileContent {
	if isBinary(data) {
		return model.FileContent{Content: encodeBase64(data), Encoding: encodingBase64}
	}
	return model.FileContent{Content: string(data)}
}

func requireAbs(
	abs string,
) error {
	isClean := filepath.Clean(abs) == abs
	if !filepath.IsAbs(abs) || !isClean {
		return safepath.ErrNotAbsolute
	}
	return nil
}
