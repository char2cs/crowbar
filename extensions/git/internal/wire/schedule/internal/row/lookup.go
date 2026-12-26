package row

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"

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
	found, err := l.CheckoutOf(owner, path, listed)
	return found.Branch, err
}

func (l Lookup) CheckoutOf(
	owner domainowner.Owner,
	path string,
	listed map[string][]checkout.Entry,
) (
	found checkout.Entry,
	err error,
) {
	if owner.Kind == domainowner.KindPlaceholder {
		return checkout.Entry{Branch: owner.Branch}, nil
	}
	if path == "" {
		return checkout.Entry{}, nil
	}
	entries, known := listed[owner.Root]
	if !known {
		entries, err = l.Lister.List(owner.Root)
		if err != nil && !problem.IsMissing(err) {
			return checkout.Entry{}, fmt.Errorf("schedule: list worktrees of %s: %w", owner.Root, err)
		}
		listed[owner.Root] = entries
	}
	at := slices.IndexFunc(entries, func(candidate checkout.Entry) bool { return candidate.Path == path })
	if at < 0 {
		return checkout.Entry{}, nil
	}
	return entries[at], nil
}
