package collect

import (
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/match"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

const (
	nulFlag       = "-z"
	cachedFlag    = "--cached"
	recurseFlag   = "--recurse-submodules"
	pathsMark     = "--"
	ignoreFiles   = ":(glob)**/.gitignore"
	modulesFile   = ".gitmodules"
	modulesMarked = ":(glob)" + modulesFile
	nulSeparator  = "\x00"
)

func (c *collector) ignoreDirs(
	runner Runner,
	untracked []string,
	ignored []string,
) (
	dirs []string,
	err error,
) {
	names, err := list(runner, c.root, cachedFlag, othersFlag, standardFlag, pathsMark, ignoreFiles, modulesMarked)
	if err != nil {
		return nil, err
	}
	if slices.Contains(names, modulesFile) {
		inside, err := list(runner, c.root, cachedFlag, recurseFlag, pathsMark, ignoreFiles)
		if err != nil {
			return nil, err
		}
		names = append(names, inside...)
	}
	for _, entry := range untracked {
		inside, err := c.nested(runner, entry)
		if err != nil {
			return nil, err
		}
		names = append(names, inside...)
	}
	return parentsFirst(append(names, ignored...)), nil
}

func (c *collector) nested(
	runner Runner,
	entry string,
) (
	names []string,
	err error,
) {
	if !strings.HasSuffix(entry, match.RootMark) {
		return nil, nil
	}
	root := filepath.Join(c.root, entry)
	repository, err := c.files.Exists(filepath.Join(root, gitDir))
	if err != nil || !repository {
		return nil, err
	}
	inside, err := list(runner, root, cachedFlag, othersFlag, standardFlag, pathsMark, ignoreFiles)
	var refused *cli.GitError
	if errors.As(err, &refused) {
		return []string{entry + listing.RulesFile}, nil
	}
	if err != nil {
		return nil, err
	}
	for _, name := range inside {
		names = append(names, entry+name)
	}
	return names, nil
}

func list(
	runner Runner,
	root string,
	args ...string,
) (
	names []string,
	err error,
) {
	out, err := runner.Run(root, append([]string{lsFilesOp, nulFlag}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("ignore: ls-files %s: %w", root, err)
	}
	for name := range strings.SplitSeq(out, nulSeparator) {
		if name != "" {
			names = append(names, strings.Clone(name))
		}
	}
	return names, nil
}

func parentsFirst(names []string) (dirs []string) {
	for _, name := range names {
		if path.Base(name) != listing.RulesFile {
			continue
		}
		dir := path.Dir(name)
		if dir == "." {
			dir = ""
		}
		dirs = append(dirs, dir)
	}
	slices.SortFunc(dirs, bySegments)
	return slices.Compact(dirs)
}

func bySegments(
	a string,
	b string,
) int {
	return slices.Compare(strings.Split(a, match.RootMark), strings.Split(b, match.RootMark))
}
