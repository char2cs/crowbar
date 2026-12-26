package archive

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func SameInBackup(
	path string,
	root string,
	rels []string,
) (
	same map[string]bool,
	err error,
) {
	held, err := backupDigests(path, rels)
	if err != nil {
		return nil, err
	}
	same = map[string]bool{}
	for _, rel := range rels {
		want, ok := held[rel]
		if !ok {
			continue
		}
		live, err := fileDigest(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, err
		}
		same[rel] = live == want
	}
	return same, nil
}

func backupDigests(
	path string,
	rels []string,
) (
	held Digests,
	err error,
) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("migrate: backup: inspect %s: %w", path, err)
	}
	if !info.IsDir() {
		return ReadDigests(path)
	}
	held = Digests{}
	for _, rel := range rels {
		if !strings.HasPrefix(rel, "state/") {
			continue
		}
		sum, err := fileDigest(filepath.Join(path, filepath.FromSlash(rel)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		held[rel] = sum
	}
	return held, nil
}

func fileDigest(
	path string,
) (
	_ [sha256.Size]byte,
	err error,
) {
	in, err := os.Open(filepath.Clean(path))
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	hash := sha256.New()
	if _, err := io.Copy(hash, in); err != nil {
		return [sha256.Size]byte{}, fmt.Errorf("migrate: hash %s: %w", path, err)
	}
	return [sha256.Size]byte(hash.Sum(nil)), nil
}
