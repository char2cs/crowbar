package layout

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
)

var errDiffers = errors.New("layout: the directory differs from its files")

func Write(
	dir string,
	files map[string][]byte,
) error {
	return populate(dir, files, fillAndClose)
}

func WriteDurable(
	dir string,
	files map[string][]byte,
) error {
	if err := populate(dir, files, FillAndSync); err != nil {
		return err
	}
	return syncDirs(dir, files)
}

func populate(
	dir string,
	files map[string][]byte,
	fill func(file *os.File, data []byte) error,
) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err = writeMember(root, name, files[name], fill); err != nil {
			return errors.Join(err, root.Close())
		}
	}
	return root.Close()
}

func writeMember(
	root *os.Root,
	name string,
	content []byte,
	fill func(file *os.File, data []byte) error,
) error {
	if err := root.MkdirAll(path.Dir(name), DirMode); err != nil {
		return err
	}
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, FileMode)
	if err != nil {
		return err
	}
	return fill(file, content)
}

func fillAndClose(
	file *os.File,
	data []byte,
) error {
	_, err := file.Write(data)
	return errors.Join(err, file.Close())
}

func syncDirs(
	dir string,
	files map[string][]byte,
) error {
	dirs := map[string]struct{}{".": {}}
	for name := range files {
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			dirs[parent] = struct{}{}
		}
	}
	for _, rel := range slices.Sorted(maps.Keys(dirs)) {
		if err := SyncDir(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	return nil
}

func Holds(
	dir string,
	files map[string][]byte,
) (
	held bool,
	err error,
) {
	return holds(dir, len(files), func(name string) (func([]byte) bool, bool) {
		want, listed := files[name]
		return func(got []byte) bool { return bytes.Equal(got, want) }, listed
	})
}

func HoldsDigests(
	dir string,
	digests map[string]string,
) (
	held bool,
	err error,
) {
	return holds(dir, len(digests), func(name string) (func([]byte) bool, bool) {
		want, listed := digests[name]
		return func(got []byte) bool {
			sum := sha256.Sum256(got)
			return hex.EncodeToString(sum[:]) == want
		}, listed
	})
}

type expectation func(name string) (matches func([]byte) bool, listed bool)

func holds(
	dir string,
	count int,
	expected expectation,
) (
	held bool,
	err error,
) {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil || !info.IsDir() {
		return false, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false, err
	}
	held, err = matches(root, count, expected)
	return held, errors.Join(err, root.Close())
}

func matches(
	root *os.Root,
	count int,
	expected expectation,
) (
	bool,
	error,
) {
	found := 0
	err := fs.WalkDir(root.FS(), ".", func(
		name string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil || entry.IsDir() {
			return err
		}
		found++
		return compare(root, name, entry, expected)
	})
	if errors.Is(err, errDiffers) {
		return false, nil
	}
	return err == nil && found == count, err
}

func compare(
	root *os.Root,
	name string,
	entry fs.DirEntry,
	expected expectation,
) error {
	equal, listed := expected(name)
	if !listed || !entry.Type().IsRegular() {
		return errDiffers
	}
	got, err := root.ReadFile(filepath.FromSlash(name))
	if err == nil && !equal(got) {
		return errDiffers
	}
	return err
}
