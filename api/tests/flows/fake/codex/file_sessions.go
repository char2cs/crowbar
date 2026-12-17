package codex

import (
	"fmt"
	"os"
	"path/filepath"
)

const (
	sessionDirMode  = 0o750
	sessionFileMode = 0o600
	refusedSuffix   = ".refused"
	rememberedExt   = ".session"
)

type fileSessions struct {
	dir string
}

func NewFileSessions(
	dir string,
) Sessions {
	return &fileSessions{dir: dir}
}

func (f *fileSessions) Known(
	id string,
) bool {
	return exists(f.path(id, rememberedExt)) && !exists(f.path(id, refusedSuffix))
}

func (f *fileSessions) Remember(
	id string,
) error {
	if exists(f.path(id, refusedSuffix)) {
		return nil
	}
	return f.mark(id, rememberedExt)
}

func (f *fileSessions) Refuse(
	id string,
) error {
	return f.mark(id, refusedSuffix)
}

func (f *fileSessions) mark(
	id string,
	suffix string,
) error {
	if err := os.MkdirAll(f.dir, sessionDirMode); err != nil {
		return fmt.Errorf("mark session: %w", err)
	}
	if err := os.WriteFile(f.path(id, suffix), nil, sessionFileMode); err != nil {
		return fmt.Errorf("mark session: %w", err)
	}
	return nil
}

func (f *fileSessions) path(
	id string,
	suffix string,
) string {
	return filepath.Join(f.dir, filepath.Base(id)+suffix)
}

func exists(
	path string,
) bool {
	_, err := os.Stat(path)
	return err == nil
}
