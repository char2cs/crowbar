package schedule

import (
	"fmt"

	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type chips struct {
	folders    Folders
	threads    threadView
	branches   lookup
	statuses   Statuses
	forge      schedule.Forge
	decorating Decorating
}

func (c chips) Set(
	space string,
	key string,
	threads []string,
) error {
	found, err := c.folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
	listed := tree(found)
	checkout, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	checkout.Pull = c.pullOf(checkout)
	return c.decorating.Chips(checkout, threads)
}

func (c chips) Pull(
	space string,
	key string,
	pull schedule.Pull,
) error {
	found, err := c.folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
	listed := tree(found)
	checkout, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	checkout.Pull = decoratecheckout.Pull(pull)
	threads, err := c.threadsUnder(listed, key)
	if err != nil {
		return err
	}
	return c.decorating.Chips(checkout, threads)
}

func (c chips) Release(thread string) error {
	return c.decorating.Release(thread)
}

func (c chips) checkoutOf(
	space string,
	key string,
	listed tree,
) (
	checkout decoratecheckout.Checkout,
	placed bool,
	err error,
) {
	target, owner, placeable := placement(listed, key)
	if !placeable {
		return decoratecheckout.Checkout{}, false, nil
	}
	place, err := c.placeOf(owner, target, listed)
	if err != nil {
		return decoratecheckout.Checkout{}, false, err
	}
	snap, err := c.statuses.Read(*target.Spec.Path, place.Parent)
	if err != nil {
		return decoratecheckout.Checkout{}, false, fmt.Errorf("schedule: status %s: %w", *target.Spec.Path, err)
	}
	place.Branch = snap.Branch
	checkout = decoratecheckout.Checkout{
		Space:   space,
		Folder:  target.ID,
		Path:    *target.Spec.Path,
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
	}
	return checkout, true, nil
}

func (c chips) placeOf(
	owner folderowner.Owner,
	target hostfolder.Folder,
	listed tree,
) (
	place decoratecheckout.Place,
	err error,
) {
	if repo, found := listed.byKey(folderowner.RepoKey(owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if target.Spec.Parent != nil {
		place.Parent, err = c.parentBranch(listed, *target.Spec.Parent)
	}
	return place, err
}

func (c chips) parentBranch(
	listed tree,
	key string,
) (
	branch string,
	err error,
) {
	parent, found := listed.byKey(key)
	owner, owned := folderowner.ParseKey(key)
	if !found || !owned {
		return "", nil
	}
	path := ""
	if parent.Spec.Path != nil {
		path = *parent.Spec.Path
	}
	return c.branches.branchOf(owner, path, map[string][]worktree.Entry{})
}

func (c chips) pullOf(checkout decoratecheckout.Checkout) decoratecheckout.Pull {
	if checkout.Place.Branch == "" {
		return decoratecheckout.PullNone
	}
	request, err := c.forge.PollOnView(checkout.Path, checkout.Place.Branch)
	if err != nil || request == nil {
		return decoratecheckout.PullNone
	}
	switch pull := decoratecheckout.Pull(request.Status); pull {
	case decoratecheckout.PullOpen, decoratecheckout.PullMerged, decoratecheckout.PullClosed:
		return pull
	default:
		return decoratecheckout.PullNone
	}
}

func (c chips) threadsUnder(
	listed tree,
	key string,
) (
	ids []string,
	err error,
) {
	for _, under := range listed.under(key) {
		found, listErr := c.threads.List(under)
		if listErr != nil {
			return nil, fmt.Errorf("schedule: threads of %s: %w", under, listErr)
		}
		ids = append(ids, found...)
	}
	return ids, nil
}
