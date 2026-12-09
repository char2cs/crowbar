package diff

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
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

type workingTree struct {
	changes []change
}

func readWorkingTree(
	git Git,
	dir string,
) (
	tree *workingTree,
	err error,
) {
	out, err := git.Run(dir, statusOp, "--porcelain=v2", nulFlag)
	if err != nil {
		return nil, fmt.Errorf("diff: working tree: %w", err)
	}
	if err = cli.RequireSuccess("diff: working tree", out); err != nil {
		return nil, err
	}
	return &workingTree{changes: parseChanges(out.Stdout)}, nil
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

func (w *workingTree) dirty() (paths map[string]struct{}) {
	paths = make(map[string]struct{}, len(w.changes))
	for _, c := range w.changes {
		paths[c.path] = struct{}{}
	}
	return paths
}

func (w *workingTree) staged() (paths map[string]struct{}) {
	paths = make(map[string]struct{}, len(w.changes))
	for _, c := range w.changes {
		if c.staged {
			paths[c.path] = struct{}{}
		}
	}
	return paths
}

func (w *workingTree) hasTracked() bool {
	for _, c := range w.changes {
		if !c.untracked {
			return true
		}
	}
	return false
}

func (w *workingTree) merge(files []Summary) []Summary {
	dirty, staged := w.dirty(), w.staged()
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
		files = append(files, Summary{Path: c.path, Status: StatusUntracked, Uncommitted: true})
	}
	return files
}
