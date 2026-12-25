package fs

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witfs "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/fs"
	cliport "github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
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
		return nil, fmt.Errorf("fs: read %s: %w", path, host.Error(p.imports.Release, *witErr))
	}
	return handover.Values(p.imports.Release, *result.OK()), nil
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
		return nil, fmt.Errorf("fs: list %s: %w", path, host.Error(p.imports.Release, *witErr))
	}
	entries = handover.Records(p.imports.Release, *result.OK(), decodeEntry)
	if len(entries) == 0 {
		return nil, nil
	}
	return entries, nil
}

func (p port) Stat(path string) (
	listed cliport.Entry,
	err error,
) {
	result := p.imports.Stat(path)
	if witErr := result.Err(); witErr != nil {
		return cliport.Entry{}, fmt.Errorf("fs: stat %s: %w", path, host.Error(p.imports.Release, *witErr))
	}
	handover.Text(p.imports.Release, result.OK().Name)
	return cliport.Entry{ModifiedMs: result.OK().ModifiedMs, Dir: result.OK().Dir}, nil
}

func (p port) Remove(path string) error {
	result := p.imports.Remove(path, witfs.DepthSingle)
	if witErr := result.Err(); witErr != nil {
		return fmt.Errorf("fs: remove %s: %w", path, host.Error(p.imports.Release, *witErr))
	}
	return nil
}

func decodeEntry(
	release handover.Release,
	listed witfs.Entry,
) entry.Entry {
	return entry.Entry{Name: handover.Text(release, listed.Name), Dir: listed.Dir}
}
