package chip

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	domaincheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	domainowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

type Adapter struct {
	Folders    row.Folders
	Threads    chat.Threads
	Branches   row.Lookup
	Statuses   Statuses
	Forge      pr.Forge
	Decorating Decorating
}

func (c Adapter) Set(
	space string,
	key string,
	threads []string,
) error {
	found, err := c.Folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
	listed := row.Tree(found)
	checkout, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	checkout.Pull = c.pullOf(checkout)
	return c.Decorating.Chips(checkout, threads)
}

func (c Adapter) Pull(
	space string,
	key string,
	pull pr.Pull,
) error {
	found, err := c.Folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
	listed := row.Tree(found)
	checkout, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	checkout.Pull = domaincheckout.Pull(pull)
	threads, err := c.threadsUnder(listed, key)
	if err != nil {
		return err
	}
	return c.Decorating.Chips(checkout, threads)
}

func (c Adapter) Release(thread string) error {
	return c.Decorating.Release(thread)
}

func (c Adapter) checkoutOf(
	space string,
	key string,
	listed row.Tree,
) (
	checkout domaincheckout.Checkout,
	placed bool,
	err error,
) {
	target, owner, placeable := placement(listed, key)
	if !placeable {
		return domaincheckout.Checkout{}, false, nil
	}
	place, err := c.placeOf(owner, target, listed)
	if err != nil {
		return domaincheckout.Checkout{}, false, err
	}
	snap, err := c.Statuses.Read(*target.Spec.Path, place.Parent)
	if err != nil {
		return domaincheckout.Checkout{}, false, fmt.Errorf("schedule: status %s: %w", *target.Spec.Path, err)
	}
	place.Branch = snap.Branch
	checkout = domaincheckout.Checkout{
		Space:   space,
		Folder:  target.ID,
		Path:    *target.Spec.Path,
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
	}
	return checkout, true, nil
}

func (c Adapter) placeOf(
	owner domainowner.Owner,
	target spec.Folder,
	listed row.Tree,
) (
	place domaincheckout.Place,
	err error,
) {
	if repo, found := listed.ByKey(domainowner.RepoKey(owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if target.Spec.Parent != nil {
		place.Parent, err = c.parentBranch(listed, *target.Spec.Parent)
	}
	return place, err
}

func (c Adapter) parentBranch(
	listed row.Tree,
	key string,
) (
	branch string,
	err error,
) {
	parent, found := listed.ByKey(key)
	owner, owned := domainowner.ParseKey(key)
	if !found || !owned {
		return "", nil
	}
	path := ""
	if parent.Spec.Path != nil {
		path = *parent.Spec.Path
	}
	return c.Branches.BranchOf(owner, path, map[string][]checkout.Entry{})
}

func (c Adapter) pullOf(checkout domaincheckout.Checkout) domaincheckout.Pull {
	if checkout.Place.Branch == "" {
		return domaincheckout.PullNone
	}
	request, err := c.Forge.PollOnView(checkout.Path, checkout.Place.Branch)
	if err != nil || request == nil {
		return domaincheckout.PullNone
	}
	switch pull := domaincheckout.Pull(request.Status); pull {
	case domaincheckout.PullOpen, domaincheckout.PullMerged, domaincheckout.PullClosed:
		return pull
	default:
		return domaincheckout.PullNone
	}
}

func (c Adapter) threadsUnder(
	listed row.Tree,
	key string,
) (
	ids []string,
	err error,
) {
	for _, under := range listed.Under(key) {
		found, listErr := c.Threads.List(under)
		if listErr != nil {
			return nil, fmt.Errorf("schedule: threads of %s: %w", under, listErr)
		}
		ids = append(ids, found...)
	}
	return ids, nil
}
