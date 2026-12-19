package row

import (
	"fmt"
	"slices"

	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Lookup struct {
	Lister Lister
}

func (l Lookup) BranchOf(
	owner domainowner.Owner,
	path string,
	listed map[string][]worktree.Entry,
) (
	branch string,
	err error,
) {
	if owner.Kind == domainowner.KindPlaceholder {
		return owner.Branch, nil
	}
	if path == "" {
		return "", nil
	}
	entries, known := listed[owner.Root]
	if !known {
		entries, err = l.Lister.List(owner.Root)
		if err != nil {
			return "", fmt.Errorf("schedule: list worktrees of %s: %w", owner.Root, err)
		}
		listed[owner.Root] = entries
	}
	at := slices.IndexFunc(entries, func(candidate worktree.Entry) bool { return candidate.Path == path })
	if at < 0 {
		return "", nil
	}
	return entries[at].Branch, nil
}
