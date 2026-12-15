package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type lookup struct {
	lister Lister
}

func (l lookup) branchOf(
	owner folder.Owner,
	path string,
	listed map[string][]worktree.Entry,
) string {
	if owner.Kind == folder.KindPlaceholder {
		return owner.Branch
	}
	if path == "" {
		return ""
	}
	entries, known := listed[owner.Root]
	if !known {
		entries = l.entriesOf(owner.Root)
		listed[owner.Root] = entries
	}
	for _, candidate := range entries {
		if candidate.Path == path {
			return candidate.Branch
		}
	}
	return ""
}

func (l lookup) entriesOf(root string) []worktree.Entry {
	entries, err := l.lister.List(root)
	if err != nil {
		return nil
	}
	return entries
}
