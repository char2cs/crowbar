package runner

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

func (m *session) inProgress(dir string) operation {
	gitDir := m.GitDir(dir)
	present := func(name string) bool {
		return m.Exists(filepath.Join(gitDir, name))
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

func (m *session) Abort(dir string) error {
	switch m.inProgress(dir) {
	case operationRebase:
		return m.Require("rebase --abort", dir, "rebase", "--abort")
	case operationMerge:
		return m.Require("merge --abort", dir, "merge", "--abort")
	case operationSquash:
		return m.Require("reset --merge", dir, "reset", "--merge")
	case operationNone:
	}
	return errNoOperation
}
