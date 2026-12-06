package replace

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/match"
)

const (
	sniffBytes = 8192
	tempPrefix = ".crowbar-replace-"
)

func ApplyToFile(
	absPath string,
	re *regexp.Regexp,
	replacement string,
) error {
	info, statErr := os.Stat(absPath)
	if statErr != nil {
		return fmt.Errorf("replace: stat %s: %w", absPath, statErr)
	}

	binary, sniffErr := sniffBinary(absPath)
	if sniffErr != nil {
		return sniffErr
	}
	if binary {
		return nil
	}

	data, readErr := os.ReadFile(filepath.Clean(absPath))
	if readErr != nil {
		return fmt.Errorf("replace: read %s: %w", absPath, readErr)
	}

	updated := re.ReplaceAllString(string(data), replacement)

	if writeErr := writeAtomic(absPath, updated, info.Mode()); writeErr != nil {
		return fmt.Errorf("replace: write %s: %w", absPath, writeErr)
	}
	return nil
}

func sniffBinary(
	absPath string,
) (
	binary bool,
	err error,
) {
	f, openErr := os.Open(filepath.Clean(absPath))
	if openErr != nil {
		return false, fmt.Errorf("replace: open for sniff %s: %w", absPath, openErr)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("replace: close %s: %w", absPath, closeErr))
		}
	}()

	sample := make([]byte, sniffBytes)
	n, readErr := f.Read(sample)
	if readErr != nil && !errors.Is(readErr, io.EOF) {
		return false, fmt.Errorf("replace: sniff %s: %w", absPath, readErr)
	}
	return match.IsBinary(sample[:n]), nil
}

func writeAtomic(
	dst string,
	content string,
	originalMode os.FileMode,
) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(dst), tempPrefix+"*")
	if err != nil {
		return fmt.Errorf("replace: create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(tmpName))
		}
	}()

	if _, writeErr := tmp.WriteString(content); writeErr != nil {
		return errors.Join(fmt.Errorf("replace: write temp: %w", writeErr), tmp.Close())
	}
	if closeErr := tmp.Close(); closeErr != nil {
		return fmt.Errorf("replace: close temp: %w", closeErr)
	}
	if chmodErr := os.Chmod(tmpName, originalMode); chmodErr != nil {
		return fmt.Errorf("replace: chmod %s: %w", tmpName, chmodErr)
	}
	if renameErr := os.Rename(tmpName, dst); renameErr != nil {
		return fmt.Errorf("replace: rename: %w", renameErr)
	}
	return nil
}
