package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	reasonFilePath = "file path %q must be relative, without .. segments"
	whatFile       = "file %s"
)

func (v *bundleVersions) Manifest(
	id domain.ExtensionID,
) (
	[]byte,
	error,
) {
	return v.File(id, manifestName)
}

func (v *bundleVersions) File(
	id domain.ExtensionID,
	name string,
) (
	data []byte,
	err error,
) {
	if !relativeUIPath(name) {
		return nil, fault.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	version, err := v.Current(id)
	if err != nil {
		return nil, err
	}
	return v.fileAt(id, version, name)
}

func (v *bundleVersions) fileAt(
	id domain.ExtensionID,
	version string,
	name string,
) (
	data []byte,
	err error,
) {
	if !relativeUIPath(name) {
		return nil, fault.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	root, err := os.OpenRoot(v.versionDir(id, version))
	if err != nil {
		return nil, err
	}
	data, err = root.ReadFile(filepath.FromSlash(name))
	err = errors.Join(err, root.Close())
	if errors.Is(err, os.ErrNotExist) {
		return nil, fault.NotFound{What: fmt.Sprintf(whatFile, name)}
	}
	return data, err
}
