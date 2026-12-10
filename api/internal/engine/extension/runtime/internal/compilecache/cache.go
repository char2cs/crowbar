package compilecache

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	dirMode     os.FileMode = 0o700
	indexSuffix             = ".index"
)

var ErrInvalidKey = problem.New(problem.InvalidArgument, "compile cache key is not a sha256 digest")

type Cache struct {
	dir string
}

func New(dir string) *Cache {
	return &Cache{dir: dir}
}

func (c *Cache) Get(
	sha string,
	runtimeVersion string,
) (
	code []byte,
	hit bool,
	err error,
) {
	if !validKey(sha) {
		return nil, false, ErrInvalidKey
	}
	rec, found, err := c.readRecord(sha)
	if err != nil || !found {
		return nil, false, err
	}
	data, err := os.ReadFile(c.entryPath(sha))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, false, fmt.Errorf("compile cache: read entry: %w", err)
	}
	if err != nil || !rec.matches(runtimeVersion, data) {
		return nil, false, c.discard(sha)
	}
	return data, true, nil
}

func (c *Cache) Put(
	sha string,
	runtimeVersion string,
	code []byte,
) error {
	if !validKey(sha) {
		return ErrInvalidKey
	}
	if err := os.MkdirAll(c.dir, dirMode); err != nil {
		return fmt.Errorf("compile cache: create dir: %w", err)
	}
	if err := writeAtomic(c.entryPath(sha), code); err != nil {
		return fmt.Errorf("compile cache: write entry: %w", err)
	}
	encoded, err := newRecord(runtimeVersion, code).encode()
	if err != nil {
		return fmt.Errorf("compile cache: encode index: %w", err)
	}
	if err := writeAtomic(c.indexPath(sha), encoded); err != nil {
		return fmt.Errorf("compile cache: write index: %w", err)
	}
	return nil
}

func (c *Cache) Entries() (
	count int,
	err error,
) {
	names, err := os.ReadDir(c.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("compile cache: list entries: %w", err)
	}
	for _, name := range names {
		if strings.HasSuffix(name.Name(), indexSuffix) {
			count++
		}
	}
	return count, nil
}

func (c *Cache) readRecord(sha string) (
	rec record,
	found bool,
	err error,
) {
	raw, err := os.ReadFile(c.indexPath(sha))
	if errors.Is(err, fs.ErrNotExist) {
		return record{}, false, nil
	}
	if err != nil {
		return record{}, false, fmt.Errorf("compile cache: read index: %w", err)
	}
	rec, err = decodeRecord(raw)
	if err != nil {
		return record{}, false, c.discard(sha)
	}
	return rec, true, nil
}

func (c *Cache) discard(sha string) error {
	indexErr := removeIfPresent(c.indexPath(sha))
	entryErr := removeIfPresent(c.entryPath(sha))
	if err := errors.Join(indexErr, entryErr); err != nil {
		return fmt.Errorf("compile cache: discard: %w", err)
	}
	return nil
}

func (c *Cache) entryPath(sha string) string {
	return filepath.Join(c.dir, sha)
}

func (c *Cache) indexPath(sha string) string {
	return filepath.Join(c.dir, sha+indexSuffix)
}

func removeIfPresent(path string) error {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
