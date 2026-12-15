package fs

import (
	"fmt"
	"slices"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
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
	if failure := result.Err(); failure != nil {
		return nil, fmt.Errorf("fs: read %s: %w", path, decodeError(*failure))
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
	entries []Entry,
	err error,
) {
	result := p.imports.List(path)
	if failure := result.Err(); failure != nil {
		return nil, fmt.Errorf("fs: list %s: %w", path, decodeError(*failure))
	}
	for _, entry := range result.OK().Slice() {
		entries = append(entries, Entry{Name: entry.Name, Dir: entry.Dir})
	}
	return entries, nil
}

func (p port) Stat(path string) (
	entry cli.Entry,
	err error,
) {
	result := p.imports.Stat(path)
	if failure := result.Err(); failure != nil {
		return cli.Entry{}, fmt.Errorf("fs: stat %s: %w", path, decodeError(*failure))
	}
	return cli.Entry{ModifiedMs: result.OK().ModifiedMs}, nil
}

func (p port) Remove(path string) error {
	result := p.imports.Remove(path, witfs.DepthSingle)
	if failure := result.Err(); failure != nil {
		return fmt.Errorf("fs: remove %s: %w", path, decodeError(*failure))
	}
	return nil
}
