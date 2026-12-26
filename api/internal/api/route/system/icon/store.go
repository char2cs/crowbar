package icon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

const (
	dirMode  = 0o700
	fileMode = 0o600
)

func Store(
	path string,
	data []byte,
) error {
	if err := os.MkdirAll(filepath.Dir(path), dirMode); err != nil {
		return fmt.Errorf("could not create icon directory: %w", err)
	}
	if err := os.WriteFile(path, data, fileMode); err != nil {
		return fmt.Errorf("write error: %w", err)
	}
	return nil
}

func Remove(
	ctx context.Context,
	path string,
) {
	err := os.Remove(path)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return
	}
	slog.WarnContext(ctx, "icons: remove the stored icon", "path", path, "err", err)
}
