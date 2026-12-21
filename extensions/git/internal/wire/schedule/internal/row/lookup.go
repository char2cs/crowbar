package row

import (
	"fmt"
	"slices"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
)

type Lookup struct {
	Lister Lister
}

func (l Lookup) BranchOf(
	owner domainowner.Owner,
	path string,
	listed map[string][]checkout.Entry,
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
	at := slices.IndexFunc(entries, func(candidate checkout.Entry) bool { return candidate.Path == path })
	if at < 0 {
		return "", nil
	}
	return entries[at].Branch, nil
}
