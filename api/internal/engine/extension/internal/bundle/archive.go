package bundle

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	reasonUnsafeName = "unsafe file name"
	reasonDuplicate  = "listed twice in the archive"
	reasonNotRegular = "is not a regular file"
	reasonTooLarge   = "unpacks to more than %d bytes"
	reasonNoManifest = "the archive has no " + manifestName
	backslash        = `\`
)

func unzip(
	raw []byte,
) (
	archive map[string][]byte,
	err error,
) {
	reader, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, reject(packageKey, err.Error())
	}
	archive = make(map[string][]byte, len(reader.File))
	remaining := int64(maxUnpackedBytes)
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		content, err := readEntry(entry, archive, remaining)
		if err != nil {
			return nil, err
		}
		archive[entry.Name] = content
		remaining -= int64(len(content))
	}
	return archive, nil
}

func readEntry(
	entry *zip.File,
	taken map[string][]byte,
	remaining int64,
) (
	content []byte,
	err error,
) {
	if err = checkEntry(entry, taken); err != nil {
		return nil, err
	}
	if entry.FileInfo().Size() > remaining {
		return nil, rejectf(entry.Name, reasonTooLarge, maxUnpackedBytes)
	}
	file, err := entry.Open()
	if err != nil {
		return nil, reject(entry.Name, err.Error())
	}
	content, err = io.ReadAll(io.LimitReader(file, remaining+1))
	if err = joinClose(err, file); err != nil {
		return nil, reject(entry.Name, err.Error())
	}
	if int64(len(content)) > remaining {
		return nil, rejectf(entry.Name, reasonTooLarge, maxUnpackedBytes)
	}
	return content, nil
}

func checkEntry(
	entry *zip.File,
	taken map[string][]byte,
) error {
	if !fs.ValidPath(entry.Name) || strings.Contains(entry.Name, backslash) {
		return reject(entry.Name, reasonUnsafeName)
	}
	if !entry.Mode().IsRegular() {
		return reject(entry.Name, reasonNotRegular)
	}
	if _, repeated := taken[entry.Name]; repeated {
		return reject(entry.Name, reasonDuplicate)
	}
	return nil
}

func joinClose(
	err error,
	file io.Closer,
) error {
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func manifestOf(
	archive map[string][]byte,
) (
	[]byte,
	error,
) {
	data, present := archive[manifestName]
	if !present {
		return nil, reject(manifestName, reasonNoManifest)
	}
	return data, nil
}

const (
	reasonNotInFiles = "file is not listed in files"
	reasonMissing    = "listed in files but missing from the package"
	reasonChanged    = "sha256 differs from files"
	reasonNoWasm     = "the component is not listed in files"
	reasonVersion    = "version %q is not usable as a directory name"
)

func verify(
	spec UnpackSpec,
	archive map[string][]byte,
) error {
	for _, name := range slices.Sorted(maps.Keys(archive)) {
		if _, listed := spec.Files[name]; !listed && name != manifestName {
			return reject(name, reasonNotInFiles)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(spec.Files)) {
		if err := verifyFile(name, spec.Files[name], archive); err != nil {
			return err
		}
	}
	if _, listed := spec.Files[spec.Wasm]; !listed {
		return reject(spec.Wasm, reasonNoWasm)
	}
	if !usableSegment(spec.Version) {
		return rejectf(spec.ID, reasonVersion, spec.Version)
	}
	return nil
}

func verifyFile(
	name string,
	digest string,
	archive map[string][]byte,
) error {
	content, present := archive[name]
	if !present {
		return reject(name, reasonMissing)
	}
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) != digest {
		return reject(name, reasonChanged)
	}
	return nil
}

var ErrUnpackRejected = problem.New(problem.InvalidArgument, "bad package")

type UnpackRejected struct {
	Key    string
	Reason string
}

func (e UnpackRejected) Error() string {
	return ErrUnpackRejected.Error() + ": " + e.Key + ": " + e.Reason
}

func (e UnpackRejected) Unwrap() error { return ErrUnpackRejected }

func reject(
	key string,
	reason string,
) error {
	return UnpackRejected{Key: key, Reason: reason}
}

func rejectf(
	key string,
	format string,
	args ...any,
) error {
	return UnpackRejected{Key: key, Reason: fmt.Sprintf(format, args...)}
}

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
	if err = os.MkdirAll(v.idDir(id), DirMode); err != nil {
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
	return target, SyncDir(v.idDir(id))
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
	if errors.Is(err, model.ErrNotFound) {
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
	return errors.Join(root.Close(), SyncDir(partial))
}

func writeMember(
	root *os.Root,
	name string,
	content []byte,
) error {
	if err := root.MkdirAll(path.Dir(name), DirMode); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fileMode)
	if err != nil {
		return err
	}
	return fillAndSync(file, content)
}
