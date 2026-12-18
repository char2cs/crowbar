package bundle

import (
	"errors"
	"maps"
	"os"
	"path"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func (v *bundleVersions) unpack(
	id domain.ExtensionID,
	version string,
	archive map[string][]byte,
) (
	created string,
	err error,
) {
	target := v.versionDir(id, version)
	kept, err := v.discardLeftover(id, version, target)
	if err != nil || kept {
		return "", err
	}
	if err = os.MkdirAll(v.idDir(id), dirMode); err != nil {
		return "", err
	}
	partial, err := os.MkdirTemp(v.idDir(id), partialPrefix+"*")
	if err != nil {
		return "", err
	}
	if err = fillPartial(partial, archive); err != nil {
		return "", errors.Join(err, os.RemoveAll(partial))
	}
	if err = os.Rename(partial, target); err != nil {
		return "", errors.Join(err, os.RemoveAll(partial))
	}
	return target, syncDir(v.idDir(id))
}

func (v *bundleVersions) discardLeftover(
	id domain.ExtensionID,
	version string,
	target string,
) (
	kept bool,
	err error,
) {
	if _, statErr := os.Stat(target); errors.Is(statErr, os.ErrNotExist) {
		return false, nil
	}
	referenced, err := v.isReferenced(id, version)
	if err != nil || referenced {
		return referenced, err
	}
	return false, os.RemoveAll(target)
}

func (v *bundleVersions) isReferenced(
	id domain.ExtensionID,
	version string,
) (
	bool,
	error,
) {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, previous, err := v.read(id)
	if errors.Is(err, fault.ErrNotFound) {
		return false, nil
	}
	return err == nil && (current == version || previous == version), err
}

func fillPartial(
	partial string,
	archive map[string][]byte,
) error {
	root, err := os.OpenRoot(partial)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(archive)) {
		if err = writeMember(root, name, archive[name]); err != nil {
			return errors.Join(err, root.Close())
		}
	}
	return errors.Join(root.Close(), syncDir(partial))
}

func writeMember(
	root *os.Root,
	name string,
	content []byte,
) error {
	if err := root.MkdirAll(path.Dir(name), dirMode); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	return fillAndSync(file, content)
}
