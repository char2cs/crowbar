package stage

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

var ErrArtifactName = errors.New("engine: artifact name must be a plain file name")

type Artifacts struct {
	Dir string
}

func (a Artifacts) Keep(
	name string,
	content io.Reader,
) (
	err error,
) {
	if name == "" || filepath.Base(name) != name {
		return fmt.Errorf("keep artifact %q: %w", name, ErrArtifactName)
	}
	if err = os.MkdirAll(a.Dir, sandbox.DirMode); err != nil {
		return fmt.Errorf("keep artifact %s: %w", name, err)
	}
	root, err := os.OpenRoot(a.Dir)
	if err != nil {
		return fmt.Errorf("keep artifact %s: %w", name, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	file, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, FileMode)
	if err != nil {
		return fmt.Errorf("keep artifact %s: %w", name, err)
	}
	_, copyErr := io.Copy(file, content)
	return errors.Join(copyErr, file.Close())
}

func (a Artifacts) KeepFile(
	name string,
	path string,
) (
	err error,
) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("keep artifact %s: %w", name, err)
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	source, err := root.Open(filepath.Base(path))
	if err != nil {
		return fmt.Errorf("keep artifact %s: %w", name, err)
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	return a.Keep(name, source)
}
