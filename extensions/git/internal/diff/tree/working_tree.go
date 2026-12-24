package tree

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/arg"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

const (
	recordSeparator = "\x00"
	ordinaryPrefix  = "1 "
	renamedPrefix   = "2 "
	unmergedPrefix  = "u "
	untrackedPrefix = "? "
	ordinaryFields  = 9
	renamedFields   = 10
	unmergedFields  = 11
	codeField       = 1
	ordinaryPath    = 8
	renamedPath     = 9
	unmergedPath    = 10
	codeLength      = 2
	unchanged       = '.'
	renamedCode     = 'R'
	copiedCode      = 'C'
)

type WorkingTree struct {
	changes []change
}

func ReadWorkingTree(
	git port.Git,
	dir string,
) (
	tree *WorkingTree,
	err error,
) {
	out, err := git.Run(dir, arg.StatusOp, "--porcelain=v2", arg.NulFlag)
	if err != nil {
		return nil, fmt.Errorf("diff: working tree: %w", err)
	}
	if err = cli.RequireSuccess("diff: working tree", out); err != nil {
		return nil, err
	}
	changes, err := openNewFolders(git, dir, parseChanges(out.Stdout))
	if err != nil {
		return nil, err
	}
	return &WorkingTree{changes: changes}, nil
}

func parseChanges(stdout string) (changes []change) {
	records := strings.Split(stdout, recordSeparator)
	for i := 0; i < len(records); i++ {
		changes = append(changes, changesOf(records[i])...)
		if strings.HasPrefix(records[i], renamedPrefix) {
			i++
		}
	}
	return changes
}

func changesOf(record string) []change {
	switch {
	case strings.HasPrefix(record, ordinaryPrefix):
		return ordinaryChanges(record)
	case strings.HasPrefix(record, renamedPrefix):
		return renamedChanges(record)
	case strings.HasPrefix(record, unmergedPrefix):
		return unmergedChanges(record)
	case strings.HasPrefix(record, untrackedPrefix):
		return []change{{path: strings.TrimPrefix(record, untrackedPrefix), untracked: true}}
	}
	return nil
}

func ordinaryChanges(record string) (changes []change) {
	parts := strings.SplitN(record, " ", ordinaryFields)
	if len(parts) < ordinaryFields || len(parts[codeField]) < codeLength {
		return nil
	}
	code := parts[codeField]
	if code[0] != unchanged {
		changes = append(changes, change{path: parts[ordinaryPath], staged: true})
	}
	if code[1] != unchanged {
		changes = append(changes, change{path: parts[ordinaryPath]})
	}
	return changes
}

func renamedChanges(record string) []change {
	parts := strings.SplitN(record, " ", renamedFields)
	if len(parts) < renamedFields || len(parts[codeField]) < codeLength {
		return nil
	}
	index := parts[codeField][0]
	return []change{{path: parts[renamedPath], staged: index == renamedCode || index == copiedCode}}
}

func unmergedChanges(record string) []change {
	parts := strings.SplitN(record, " ", unmergedFields)
	if len(parts) < unmergedFields {
		return nil
	}
	return []change{{path: parts[unmergedPath]}}
}

func (w *WorkingTree) Dirty() (paths map[string]struct{}) {
	paths = make(map[string]struct{}, len(w.changes))
	for _, c := range w.changes {
		paths[c.path] = struct{}{}
	}
	return paths
}

func (w *WorkingTree) staged() (paths map[string]struct{}) {
	paths = make(map[string]struct{}, len(w.changes))
	for _, c := range w.changes {
		if c.staged {
			paths[c.path] = struct{}{}
		}
	}
	return paths
}

func (w *WorkingTree) HasTracked() bool {
	for _, c := range w.changes {
		if !c.untracked {
			return true
		}
	}
	return false
}

func (w *WorkingTree) HasUntracked() bool {
	return slices.ContainsFunc(w.changes, func(c change) bool { return c.untracked })
}

func (w *WorkingTree) Merge(files []summary.Summary) []summary.Summary {
	dirty, staged := w.Dirty(), w.staged()
	present := make(map[string]struct{}, len(files))
	for i := range files {
		files[i].Uncommitted = contains(dirty, files[i].Path)
		files[i].Staged = contains(staged, files[i].Path)
		present[files[i].Path] = struct{}{}
	}
	for _, c := range w.changes {
		if !c.untracked || contains(present, c.path) {
			continue
		}
		present[c.path] = struct{}{}
		files = append(files, summary.Summary{Path: c.path, Status: summary.StatusUntracked, Uncommitted: true})
	}
	return files
}
