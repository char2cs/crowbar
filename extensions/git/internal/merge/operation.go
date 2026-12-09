package merge

import (
	"errors"
	"path/filepath"
)

var errNoOperation = errors.New("merge: operation abort: no in-progress operation detected")

type operation int

const (
	operationNone operation = iota
	operationRebase
	operationSquash
	operationMerge
)

func (m *Service) inProgress(dir string) operation {
	gitDir := m.gitDir(dir)
	present := func(name string) bool {
		return m.exists(filepath.Join(gitDir, name))
	}
	switch {
	case present("rebase-merge"), present("rebase-apply"):
		return operationRebase
	case present("SQUASH_HEAD"):
		return operationSquash
	case present("MERGE_HEAD"):
		return operationMerge
	case present("SQUASH_MSG"):
		return operationSquash
	}
	return operationNone
}

func (m *Service) abort(dir string) error {
	switch m.inProgress(dir) {
	case operationRebase:
		return m.require("rebase --abort", dir, "rebase", "--abort")
	case operationMerge:
		return m.require("merge --abort", dir, "merge", "--abort")
	case operationSquash:
		return m.require("reset --merge", dir, "reset", "--merge")
	}
	return errNoOperation
}
