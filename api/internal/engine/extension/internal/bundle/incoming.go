package bundle

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const failedDir = "failed"

type Incoming struct {
	dir    string
	logger *slog.Logger
}

func NewIncoming(
	home string,
	logger *slog.Logger,
) *Incoming {
	return &Incoming{dir: filepath.Join(home, incomingDir), logger: logger}
}

func (i *Incoming) Files() (
	paths []string,
	err error,
) {
	entries, err := os.ReadDir(i.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && !strings.HasPrefix(entry.Name(), tempPrefix) {
			paths = append(paths, filepath.Join(i.dir, entry.Name()))
		}
	}
	return paths, nil
}
