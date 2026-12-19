package fs

import (
	"fmt"
	"slices"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/file"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/internal/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

const readChunkBytes = 1 << 20

type port struct {
	imports Imports
}

func (p port) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	result := p.imports.Read(path, offset, length)
	if witErr := result.Err(); witErr != nil {
		return nil, fmt.Errorf("fs: read %s: %w", path, wit.Error(*witErr))
	}
	return slices.Clone(result.OK().Slice()), nil
}

func (p port) ReadFile(path string) (
	content []byte,
	err error,
) {
	for {
		chunk, readErr := p.Read(path, uint64(len(content)), readChunkBytes)
		if readErr != nil {
			return nil, readErr
		}
		content = append(content, chunk...)
		if len(chunk) < readChunkBytes {
			return content, nil
		}
	}
}

func (p port) ReadDir(path string) (
	entries []entry.Entry,
	err error,
) {
	result := p.imports.List(path)
	if witErr := result.Err(); witErr != nil {
		return nil, fmt.Errorf("fs: list %s: %w", path, wit.Error(*witErr))
	}
	for _, entryValue := range result.OK().Slice() {
		entries = append(entries, entry.Entry{Name: entryValue.Name, Dir: entryValue.Dir})
	}
	return entries, nil
}

func (p port) Stat(path string) (
	entry file.Entry,
	err error,
) {
	result := p.imports.Stat(path)
	if witErr := result.Err(); witErr != nil {
		return file.Entry{}, fmt.Errorf("fs: stat %s: %w", path, wit.Error(*witErr))
	}
	return file.Entry{ModifiedMs: result.OK().ModifiedMs}, nil
}

func (p port) Remove(path string) error {
	result := p.imports.Remove(path, witfs.DepthSingle)
	if witErr := result.Err(); witErr != nil {
		return fmt.Errorf("fs: remove %s: %w", path, wit.Error(*witErr))
	}
	return nil
}
