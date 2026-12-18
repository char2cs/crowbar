package side

import (
	"fmt"
	pathpkg "path"

	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/side/internal/source"
)

type FileWorking struct {
	git   source.Git
	files source.Files
}

func NewFileWorking(
	git source.Git,
	files source.Files,
) *FileWorking {
	return &FileWorking{git: git, files: files}
}

func (w *FileWorking) Read(
	dir string,
	path string,
) (
	text string,
	present bool,
	err error,
) {
	present, err = source.Inspect(w.git, dir, path)
	if err != nil || !present {
		return "", false, err
	}
	data, err := w.files.Read(pathpkg.Join(dir, path), 0, MaxBytes+1)
	if err != nil {
		return "", false, fmt.Errorf("side: read %s: %w", path, err)
	}
	if len(data) > MaxBytes {
		return "", false, fault.TooLargeError{Path: path}
	}
	return string(data), true, nil
}
