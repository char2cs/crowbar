package tree

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
)

const (
	folderFailed    = "diff: files of new folders"
	folderSuffix    = "/"
	folderFileLimit = 1000
)

func openNewFolders(
	git port.Git,
	dir string,
	changes []change,
) (
	opened []change,
	err error,
) {
	if !slices.ContainsFunc(changes, change.isNewFolder) {
		return changes, nil
	}
	out, err := git.Run(dir, arg.ListFilesOp, arg.OthersFlag, arg.NotIgnoredFlag, arg.NulFlag)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", folderFailed, err)
	}
	if err = cli.RequireSuccess(folderFailed, out); err != nil {
		return nil, err
	}
	files := strings.Split(out.Stdout, recordSeparator)
	for _, c := range changes {
		opened = append(opened, c.open(files)...)
	}
	return opened, nil
}

func (c change) isNewFolder() bool {
	return c.untracked && strings.HasSuffix(c.path, folderSuffix)
}

func (c change) open(files []string) (inside []change) {
	if !c.isNewFolder() {
		return []change{c}
	}
	for _, file := range files {
		if strings.HasPrefix(file, c.path) {
			inside = append(inside, change{path: file, untracked: true})
		}
	}
	if len(inside) == 0 || len(inside) > folderFileLimit {
		return []change{c}
	}
	return inside
}
