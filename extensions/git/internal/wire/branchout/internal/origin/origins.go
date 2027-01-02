package origin

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port/survey"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type origins struct {
	listing  store.Listing
	defaults Defaults
	starts   Starts
}

func New(
	listing store.Listing,
	defaults Defaults,
	starts Starts,
) survey.Origins {
	return origins{listing: listing, defaults: defaults, starts: starts}
}

func (o origins) Parent(
	space string,
	root string,
) (
	key string,
	err error,
) {
	listed, err := o.listing.List(space)
	if err != nil {
		return "", fmt.Errorf("branchout: list %s: %w", space, err)
	}
	key, found := plan.RosterOf(listed, root).ByBranch[o.defaults.DefaultBranch(root)]
	if !found {
		return owner.RepoKey(root), nil
	}
	return key, nil
}

func (o origins) Start(root string) string {
	return o.starts.ParentStart(root, checkout.Parent{Branch: o.defaults.DefaultBranch(root)})
}
