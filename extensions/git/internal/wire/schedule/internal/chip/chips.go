package chip

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Chips struct {
	Folders    row.Folders
	Threads    thread.ThreadView
	Branches   row.Lookup
	Statuses   Statuses
	Forge      schedule.Forge
	Decorating Decorating
}

func (c Chips) Set(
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

func (c Chips) Pull(
	space string,
	key string,
	pull schedule.Pull,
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
	checkout.Pull = decorate.Pull(pull)
	threads, err := c.threadsUnder(listed, key)
	if err != nil {
		return err
	}
	return c.Decorating.Chips(checkout, threads)
}

func (c Chips) Release(thread string) error {
	return c.Decorating.Release(thread)
}

func (c Chips) checkoutOf(
	space string,
	key string,
	listed row.Tree,
) (
	checkout decorate.Checkout,
	placed bool,
	err error,
) {
	target, owner, placeable := placement(listed, key)
	if !placeable {
		return decorate.Checkout{}, false, nil
	}
	place, err := c.placeOf(owner, target, listed)
	if err != nil {
		return decorate.Checkout{}, false, err
	}
	snap, err := c.Statuses.Read(*target.Spec.Path, place.Parent)
	if err != nil {
		return decorate.Checkout{}, false, fmt.Errorf("schedule: status %s: %w", *target.Spec.Path, err)
	}
	place.Branch = snap.Branch
	checkout = decorate.Checkout{
		Space:   space,
		Folder:  target.ID,
		Path:    *target.Spec.Path,
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
	}
	return checkout, true, nil
}

func (c Chips) placeOf(
	owner folder.Owner,
	target hostfolder.Folder,
	listed row.Tree,
) (
	place decorate.Place,
	err error,
) {
	if repo, found := listed.ByKey(folder.RepoKey(owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if target.Spec.Parent != nil {
		place.Parent, err = c.parentBranch(listed, *target.Spec.Parent)
	}
	return place, err
}

func (c Chips) parentBranch(
	listed row.Tree,
	key string,
) (
	branch string,
	err error,
) {
	parent, found := listed.ByKey(key)
	owner, owned := folder.ParseKey(key)
	if !found || !owned {
		return "", nil
	}
	path := ""
	if parent.Spec.Path != nil {
		path = *parent.Spec.Path
	}
	return c.Branches.BranchOf(owner, path, map[string][]worktree.Entry{})
}

func (c Chips) pullOf(checkout decorate.Checkout) decorate.Pull {
	if checkout.Place.Branch == "" {
		return decorate.PullNone
	}
	request, err := c.Forge.PollOnView(checkout.Path, checkout.Place.Branch)
	if err != nil || request == nil {
		return decorate.PullNone
	}
	switch pull := decorate.Pull(request.Status); pull {
	case decorate.PullOpen, decorate.PullMerged, decorate.PullClosed:
		return pull
	default:
		return decorate.PullNone
	}
}

func (c Chips) threadsUnder(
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
