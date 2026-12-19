package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	reasonFilePath = "file path %q must be relative, without .. segments"
	whatFile       = "file %s"
)

func (v *bundleVersions) Manifest(
	id extension.ID,
) (
	[]byte,
	error,
) {
	return v.File(id, manifestName)
}

func (v *bundleVersions) File(
	id extension.ID,
	name string,
) (
	data []byte,
	err error,
) {
	if !relativeUIPath(name) {
		return nil, model.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	version, err := v.Current(id)
	if err != nil {
		return nil, err
	}
	return v.fileAt(id, version, name)
}

func (v *bundleVersions) fileAt(
	id extension.ID,
	version string,
	name string,
) (
	data []byte,
	err error,
) {
	if !relativeUIPath(name) {
		return nil, model.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	root, err := os.OpenRoot(v.versionDir(id, version))
	if err != nil {
		return nil, err
	}
	data, err = root.ReadFile(filepath.FromSlash(name))
	err = errors.Join(err, root.Close())
	if errors.Is(err, os.ErrNotExist) {
		return nil, model.NotFound{What: fmt.Sprintf(whatFile, name)}
	}
	return data, err
}
