package side

import (
	"fmt"
	pathpkg "path"
)

type FileWorking struct {
	git   Git
	files Files
}

func NewFileWorking(
	git Git,
	files Files,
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
	present, err = inspect(w.git, dir, path)
	if err != nil || !present {
		return "", false, err
	}
	data, err := w.files.Read(pathpkg.Join(dir, path), 0, MaxBytes+1)
	if err != nil {
		return "", false, fmt.Errorf("side: read %s: %w", path, err)
	}
	if len(data) > MaxBytes {
		return "", false, TooLargeError{Path: path}
	}
	return string(data), true, nil
}
