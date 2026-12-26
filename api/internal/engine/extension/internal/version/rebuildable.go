package version

import (
	"errors"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
)

const retiredSuffix = ".retired"

type rebuildable struct {
	*directory
}

func (r rebuildable) Extract(
	id extension.ID,
	version string,
	archive map[string][]byte,
) (
	created string,
	err error,
) {
	target := r.VersionDir(id, version)
	held, err := layout.Holds(target, archive)
	if err != nil || held {
		return "", err
	}
	referenced, err := r.isReferenced(id, version)
	if err != nil {
		return "", err
	}
	if err = r.replace(id, target, archive); err != nil || referenced {
		return "", err
	}
	return target, nil
}

func (r rebuildable) replace(
	id extension.ID,
	target string,
	archive map[string][]byte,
) error {
	partial, err := r.partial(id, archive, layout.Write)
	if err != nil {
		return err
	}
	retired := partial + retiredSuffix
	err = os.Rename(target, retired)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.Join(err, os.RemoveAll(partial))
	}
	if err = os.Rename(partial, target); err != nil {
		return errors.Join(err, os.RemoveAll(partial))
	}
	return os.RemoveAll(retired)
}
