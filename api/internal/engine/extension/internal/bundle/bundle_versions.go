package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	whatExtension = "extension %s"
	whatPrevious  = "previous version of %s"
	segmentBanned = `/\`
	hiddenPrefix  = "."

	pointerSeparator = "\n"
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
	current, _, err := v.read(id)
	return current, err
}

func (v *bundleVersions) Rollback(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, previous, err := v.read(id)
	if err != nil {
		return err
	}
	if previous == "" {
		return fault.NotFound{What: fmt.Sprintf(whatPrevious, id)}
	}
	if err := v.write(id, previous, ""); err != nil {
		return err
	}
	return os.RemoveAll(v.versionDir(id, current))
}

func (v *bundleVersions) Settle(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, _, err := v.read(id)
	if err != nil {
		return err
	}
	if err := v.write(id, current, ""); err != nil {
		return err
	}
	entries, err := os.ReadDir(v.idDir(id))
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if entry.Name() != current && entry.Name() != pointerName {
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
	current, _, err := v.read(id)
	if err != nil && !errors.Is(err, fault.ErrNotFound) {
		return err
	}
	if current == version {
		return nil
	}
	return v.write(id, version, current)
}

func (v *bundleVersions) read(
	id domain.ExtensionID,
) (
	current string,
	previous string,
	err error,
) {
	data, err := os.ReadFile(filepath.Join(v.idDir(id), pointerName))
	if errors.Is(err, os.ErrNotExist) {
		return "", "", fault.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err != nil {
		return "", "", err
	}
	current, previous = parsePointer(data)
	return current, previous, nil
}

func (v *bundleVersions) write(
	id domain.ExtensionID,
	current string,
	previous string,
) error {
	return writeAtomic(filepath.Join(v.idDir(id), pointerName), encodePointer(current, previous))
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

func writeAtomic(
	path string,
	data []byte,
) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return err
	}
	if err := fillAndSync(tmp, data); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return syncDir(dir)
}

func fillAndSync(
	file *os.File,
	data []byte,
) error {
	if _, err := file.Write(data); err != nil {
		return errors.Join(err, file.Close())
	}
	if err := file.Sync(); err != nil {
		return errors.Join(err, file.Close())
	}
	return file.Close()
}

func syncDir(
	dir string,
) error {
	handle, err := os.Open(filepath.Clean(dir))
	if err != nil {
		return err
	}
	return errors.Join(handle.Sync(), handle.Close())
}

func encodePointer(
	current string,
	previous string,
) []byte {
	return []byte(current + pointerSeparator + previous + pointerSeparator)
}

func parsePointer(
	data []byte,
) (
	current string,
	previous string,
) {
	current, rest, _ := strings.Cut(string(data), pointerSeparator)
	previous, _, _ = strings.Cut(rest, pointerSeparator)
	return current, previous
}

func (v *bundleVersions) Remove(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return os.RemoveAll(v.idDir(id))
}

func (v *bundleVersions) Activate(
	id domain.ExtensionID,
	version string,
) error {
	return v.swap(id, version)
}

func (v *bundleVersions) Discard(
	id domain.ExtensionID,
	version string,
) error {
	_, err := v.discardLeftover(id, version, v.versionDir(id, version))
	return err
}
