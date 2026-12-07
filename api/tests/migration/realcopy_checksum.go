package migration

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func StoreChecksums(
	root string,
) (
	sums map[string]string,
	err error,
) {
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("realcopy: open %s: %w", root, err)
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	sums = map[string]string{}
	err = fs.WalkDir(dir.FS(), ".", func(
		path string,
		entry fs.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		return recordChecksum(dir, path, sums)
	})
	if err != nil {
		return nil, fmt.Errorf("realcopy: checksums of %s: %w", root, err)
	}
	return sums, nil
}

func recordChecksum(
	root *os.Root,
	path string,
	sums map[string]string,
) error {
	data, err := root.ReadFile(path)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	sums[path] = hex.EncodeToString(sum[:])
	return nil
}
