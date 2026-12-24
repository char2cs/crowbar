package content

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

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
	return encodeFile(data), nil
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
		return model.FileContent{Content: encodeBase64(data), Encoding: encodingBase64, Version: versionOf(data)}
	}
	return model.FileContent{Content: string(data), Version: versionOf(data)}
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
