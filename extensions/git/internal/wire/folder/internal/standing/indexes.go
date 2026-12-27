package standing

import (
	"path/filepath"
	"strings"
)

const (
	gitFile      = ".git"
	gitDirPrefix = "gitdir: "
	indexFile    = "index"
)

type Indexes struct {
	files Files
}

func NewIndexes(files Files) Indexes {
	return Indexes{files: files}
}

func (i Indexes) Written(worktree string) (at uint64) {
	index, err := i.files.Stat(filepath.Join(i.gitDir(worktree), indexFile))
	if err != nil {
		return 0
	}
	return index.ModifiedMs
}

func (i Indexes) gitDir(worktree string) string {
	link, err := i.files.ReadFile(filepath.Join(worktree, gitFile))
	dir, linked := strings.CutPrefix(strings.TrimSpace(string(link)), gitDirPrefix)
	if err != nil || !linked {
		return filepath.Join(worktree, gitFile)
	}
	if filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(worktree, dir)
}
