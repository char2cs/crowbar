package version

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/version/release"
)

const (
	pointerName   = ".current"
	partialPrefix = ".unpack-"
	whatExtension = "extension %s"
	whatPrevious  = "previous version of %s"
	segmentBanned = `/\`
	hiddenPrefix  = "."

	pointerSeparator = "\n"
)

type directory struct {
	home string
	mu   sync.Mutex
}

func (v *directory) Current(
	id extension.ID,
) (
	string,
	error,
) {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, _, err := v.read(id)
	return current, err
}

func (v *directory) Rollback(
	id extension.ID,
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
	return os.RemoveAll(v.VersionDir(id, current))
}

func (v *directory) Settle(
	id extension.ID,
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

func (v *directory) swap(
	id extension.ID,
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

func (v *directory) read(
	id extension.ID,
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

func (v *directory) write(
	id extension.ID,
	current string,
	previous string,
) error {
	return writeAtomic(filepath.Join(v.idDir(id), pointerName), encodePointer(current, previous))
}

func (v *directory) idDir(
	id extension.ID,
) string {
	return filepath.Join(v.home, id.String())
}

func (v *directory) VersionDir(
	id extension.ID,
	version string,
) string {
	return filepath.Join(v.idDir(id), version)
}

func UsableSegment(
	name string,
) bool {
	return name != "" && !strings.HasPrefix(name, hiddenPrefix) && !strings.ContainsAny(name, segmentBanned)
}

func writeAtomic(
	location string,
	data []byte,
) error {
	dir := filepath.Dir(location)
	tmp, err := os.CreateTemp(dir, layout.TempPattern)
	if err != nil {
		return err
	}
	if err := layout.FillAndSync(tmp, data); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), location); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	return layout.SyncDir(dir)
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

func (v *directory) Remove(
	id extension.ID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return os.RemoveAll(v.idDir(id))
}

func (v *directory) Activate(
	id extension.ID,
	version string,
) error {
	return v.swap(id, version)
}

func (v *directory) Discard(
	id extension.ID,
	version string,
) error {
	_, err := v.discardLeftover(id, version, v.VersionDir(id, version))
	return err
}

const (
	reasonFilePath = "file path %q must be relative, without .. segments"
	whatFile       = "file %s"
)

func (v *directory) Manifest(
	id extension.ID,
) (
	[]byte,
	error,
) {
	return v.File(id, layout.ManifestName)
}

func (v *directory) File(
	id extension.ID,
	name string,
) (
	data []byte,
	err error,
) {
	if !layout.Relative(name) {
		return nil, fault.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	version, err := v.Current(id)
	if err != nil {
		return nil, err
	}
	return v.fileAt(id, version, name)
}

func (v *directory) fileAt(
	id extension.ID,
	version string,
	name string,
) (
	data []byte,
	err error,
) {
	if !layout.Relative(name) {
		return nil, fault.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	root, err := os.OpenRoot(v.VersionDir(id, version))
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

func (v *directory) Installed() (
	ids []extension.ID,
	err error,
) {
	entries, err := os.ReadDir(v.home)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		id, named := installedID(entry)
		if named && v.hasPointer(id) {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (v *directory) hasPointer(
	id extension.ID,
) bool {
	_, err := os.Stat(filepath.Join(v.idDir(id), pointerName))
	return err == nil
}

func installedID(
	entry os.DirEntry,
) (
	id extension.ID,
	named bool,
) {
	if !entry.IsDir() || !UsableSegment(entry.Name()) {
		return "", false
	}
	id, err := extension.NewID(entry.Name())
	return id, err == nil
}

func (v *directory) discardLeftover(
	id extension.ID,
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

func (v *directory) isReferenced(
	id extension.ID,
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

func (v *directory) Extract(
	id extension.ID,
	version string,
	archive map[string][]byte,
) (
	created string,
	err error,
) {
	target := v.VersionDir(id, version)
	kept, err := v.discardLeftover(id, version, target)
	if err != nil || kept {
		return "", err
	}
	if err = os.MkdirAll(v.idDir(id), layout.DirMode); err != nil {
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
	return target, layout.SyncDir(v.idDir(id))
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
	return errors.Join(root.Close(), layout.SyncDir(partial))
}

func writeMember(
	root *os.Root,
	name string,
	content []byte,
) error {
	if err := root.MkdirAll(path.Dir(name), layout.DirMode); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, layout.FileMode)
	if err != nil {
		return err
	}
	return layout.FillAndSync(file, content)
}

func (v *directory) Recover() error {
	entries, err := os.ReadDir(v.home)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if entry.IsDir() {
			failures = append(failures, sweep(filepath.Join(v.home, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func sweep(
	dir string,
) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var failures []error
	for _, entry := range entries {
		if isLeftover(entry.Name()) {
			failures = append(failures, os.RemoveAll(filepath.Join(dir, entry.Name())))
		}
	}
	return errors.Join(failures...)
}

func isLeftover(
	name string,
) bool {
	return strings.HasPrefix(name, partialPrefix) || strings.HasPrefix(name, layout.TempPrefix)
}

func (v *directory) Pinned(
	version string,
) release.Reader {
	return pinned{versions: v, version: version}
}
