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

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/layout"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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

type Versions struct {
	home string
	mu   sync.Mutex
}

func New(
	home string,
) *Versions {
	return &Versions{home: home}
}

func (v *Versions) Current(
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

func (v *Versions) Rollback(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, previous, err := v.read(id)
	if err != nil {
		return err
	}
	if previous == "" {
		return model.NotFound{What: fmt.Sprintf(whatPrevious, id)}
	}
	if err := v.write(id, previous, ""); err != nil {
		return err
	}
	return os.RemoveAll(v.VersionDir(id, current))
}

func (v *Versions) Settle(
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

func (v *Versions) swap(
	id domain.ExtensionID,
	version string,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, _, err := v.read(id)
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}
	if current == version {
		return nil
	}
	return v.write(id, version, current)
}

func (v *Versions) read(
	id domain.ExtensionID,
) (
	current string,
	previous string,
	err error,
) {
	data, err := os.ReadFile(filepath.Join(v.idDir(id), pointerName))
	if errors.Is(err, os.ErrNotExist) {
		return "", "", model.NotFound{What: fmt.Sprintf(whatExtension, id)}
	}
	if err != nil {
		return "", "", err
	}
	current, previous = parsePointer(data)
	return current, previous, nil
}

func (v *Versions) write(
	id domain.ExtensionID,
	current string,
	previous string,
) error {
	return writeAtomic(filepath.Join(v.idDir(id), pointerName), encodePointer(current, previous))
}

func (v *Versions) idDir(
	id domain.ExtensionID,
) string {
	return filepath.Join(v.home, id.String())
}

func (v *Versions) VersionDir(
	id domain.ExtensionID,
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
	path string,
	data []byte,
) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, layout.TempPattern)
	if err != nil {
		return err
	}
	if err := layout.FillAndSync(tmp, data); err != nil {
		return errors.Join(err, os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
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

func (v *Versions) Remove(
	id domain.ExtensionID,
) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return os.RemoveAll(v.idDir(id))
}

func (v *Versions) Activate(
	id domain.ExtensionID,
	version string,
) error {
	return v.swap(id, version)
}

func (v *Versions) Discard(
	id domain.ExtensionID,
	version string,
) error {
	_, err := v.discardLeftover(id, version, v.VersionDir(id, version))
	return err
}

const (
	reasonFilePath = "file path %q must be relative, without .. segments"
	whatFile       = "file %s"
)

func (v *Versions) Manifest(
	id domain.ExtensionID,
) (
	[]byte,
	error,
) {
	return v.File(id, layout.ManifestName)
}

func (v *Versions) File(
	id domain.ExtensionID,
	name string,
) (
	data []byte,
	err error,
) {
	if !layout.Relative(name) {
		return nil, model.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	version, err := v.Current(id)
	if err != nil {
		return nil, err
	}
	return v.fileAt(id, version, name)
}

func (v *Versions) fileAt(
	id domain.ExtensionID,
	version string,
	name string,
) (
	data []byte,
	err error,
) {
	if !layout.Relative(name) {
		return nil, model.Invalid{Reason: fmt.Sprintf(reasonFilePath, name)}
	}
	root, err := os.OpenRoot(v.VersionDir(id, version))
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

func (v *Versions) Installed() (
	ids []domain.ExtensionID,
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

func (v *Versions) hasPointer(
	id domain.ExtensionID,
) bool {
	_, err := os.Stat(filepath.Join(v.idDir(id), pointerName))
	return err == nil
}

func installedID(
	entry os.DirEntry,
) (
	id domain.ExtensionID,
	named bool,
) {
	if !entry.IsDir() || !UsableSegment(entry.Name()) {
		return "", false
	}
	id, err := domain.NewExtensionID(entry.Name())
	return id, err == nil
}

func (v *Versions) discardLeftover(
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

func (v *Versions) isReferenced(
	id domain.ExtensionID,
	version string,
) (
	bool,
	error,
) {
	v.mu.Lock()
	defer v.mu.Unlock()
	current, previous, err := v.read(id)
	if errors.Is(err, model.ErrNotFound) {
		return false, nil
	}
	return err == nil && (current == version || previous == version), err
}

func (v *Versions) Extract(
	id domain.ExtensionID,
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

func (v *Versions) Recover() error {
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

func (v *Versions) Pinned(
	version string,
) Pinned {
	return Pinned{versions: v, version: version}
}
