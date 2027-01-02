package untracked

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

const uncounted = -1

func Page(
	git port.Streams,
	dir string,
	from string,
	limit int,
) (
	page scan.Page,
	err error,
) {
	var paths []string
	err = Names(git, dir, func(path string) error {
		switch {
		case path < from:
			return nil
		case len(paths) == limit:
			page.Next = &scan.Position{Path: path, Untracked: true}
			return output.ErrEnough
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return scan.Page{}, err
	}
	binaries, err := binariesAmong(git, dir, paths)
	if err != nil {
		return scan.Page{}, err
	}
	lines, err := linesIn(git, dir, paths)
	if err != nil {
		return scan.Page{}, err
	}
	page.Files = make([]scan.ChangedFile, 0, len(paths))
	for _, path := range paths {
		page.Files = append(page.Files, newFile(path, binaries, lines[path]))
	}
	return page, nil
}

func newFile(
	path string,
	binaries map[string]struct{},
	lines int,
) (
	file scan.ChangedFile,
) {
	file = scan.ChangedFile{Path: path, Status: scan.StatusUntracked, Additions: lines, Hunks: []scan.HunkShape{}}
	if _, file.IsBinary = binaries[path]; file.IsBinary {
		file.Additions, file.Deletions = uncounted, uncounted
	}
	return file
}
