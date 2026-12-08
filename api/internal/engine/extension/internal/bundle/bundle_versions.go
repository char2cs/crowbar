package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	whatExtension = "extension %s"
	whatPrevious  = "previous version of %s"
	segmentBanned = `/\`
	hiddenPrefix  = "."
)

type bundleVersions struct {
	home string
	mu   sync.Mutex
}

func (v *bundleVersions) Current(
	id domain.ExtensionID,
) (
	string,
	error,
) {
	v.mu.Lock()
	defer v.mu.Unlock()
	held, err := v.read(id)
	return held.current, err
}

func (v *bundleVersions) Rollback(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	held, err := v.read(id)
	if err != nil {
		return err
	}
	if held.previous == "" {
		return model.NotFound{What: fmt.Sprintf(whatPrevious, id)}
	}
	if err := v.write(id, bundlePointer{current: held.previous}); err != nil {
		return err
	}
	return os.RemoveAll(v.versionDir(id, held.current))
}

func (v *bundleVersions) Settle(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	held, err := v.read(id)
	if err != nil {
		return err
	}
	if err := v.write(id, bundlePointer{current: held.current}); err != nil {
		return err
	}
	entries, err := os.ReadDir(v.idDir(id))
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if entry.Name() != held.current && entry.Name() != pointerName {
			failures = append(failures, os.RemoveAll(filepath.Join(v.idDir(id), entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func (v *bundleVersions) swap(
	id domain.ExtensionID,
	version string,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	held, err := v.read(id)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}
	if held.current == version {
		return nil
	}
	return v.write(id, bundlePointer{current: version, previous: held.current})
}

func (v *bundleVersions) read(
	id domain.ExtensionID,
) (
	bundlePointer,
	error,
) {
	data, err := os.ReadFile(filepath.Join(v.idDir(id), pointerName))
	if errors.Is(err, os.ErrNotExist) {
		return bundlePointer{}, model.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err != nil {
		return bundlePointer{}, err
	}
	return parseBundlePointer(data), nil
}

func (v *bundleVersions) write(
	id domain.ExtensionID,
	next bundlePointer,
) error {
	return writeAtomic(filepath.Join(v.idDir(id), pointerName), next.encode())
}

func (v *bundleVersions) idDir(
	id domain.ExtensionID,
) string {
	return filepath.Join(v.home, id.String())
}

func (v *bundleVersions) versionDir(
	id domain.ExtensionID,
	version string,
) string {
	return filepath.Join(v.idDir(id), version)
}

func usableSegment(
	name string,
) bool {
	return name != "" && !strings.HasPrefix(name, hiddenPrefix) && !strings.ContainsAny(name, segmentBanned)
}
