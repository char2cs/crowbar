package schedule

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostthread "github.com/char2cs/crowbar/extensions/git/internal/host/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type chips struct {
	folders    Folders
	threads    Threads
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
	listed, err := c.folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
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
	listed, err := c.folders.List(space)
	if err != nil {
		return fmt.Errorf("schedule: list folders of %s: %w", space, err)
	}
	checkout, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	checkout.Pull = decorate.Pull(pull)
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
	listed []hostfolder.Folder,
) (
	checkout decorate.Checkout,
	placed bool,
	err error,
) {
	target, owner, placeable := placement(listed, key)
	if !placeable {
		return decorate.Checkout{}, false, nil
	}
	place := c.placeOf(owner, target, listed)
	snap, err := c.statuses.Read(*target.Spec.Path, place.Parent)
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

func (c chips) placeOf(
	owner folder.Owner,
	target hostfolder.Folder,
	listed []hostfolder.Folder,
) (place decorate.Place) {
	if repo, found := byKey(listed, folder.RepoKey(owner.Root)); found {
		place.Repo = repo.Spec.Style.Label
		place.RepoIcon = repo.Spec.Style.Icon
	}
	if target.Spec.Parent != nil {
		place.Parent = c.parentBranch(listed, *target.Spec.Parent)
	}
	return place
}

func (c chips) parentBranch(
	listed []hostfolder.Folder,
	key string,
) string {
	parent, found := byKey(listed, key)
	owner, owned := folder.ParseKey(key)
	if !found || !owned {
		return ""
	}
	path := ""
	if parent.Spec.Path != nil {
		path = *parent.Spec.Path
	}
	return c.branches.branchOf(owner, path, map[string][]worktree.Entry{})
}

func (c chips) pullOf(checkout decorate.Checkout) decorate.Pull {
	if checkout.Place.Branch == "" {
		return decorate.PullNone
	}
	request, err := c.forge.PollOnView(checkout.Path, checkout.Place.Branch)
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

func (c chips) threadsUnder(
	listed []hostfolder.Folder,
	key string,
) (
	ids []string,
	err error,
) {
	for _, under := range foldersUnder(listed, key) {
		found, listErr := c.threads.List(under)
		if listErr != nil {
			return nil, fmt.Errorf("schedule: threads of %s: %w", under, listErr)
		}
		ids = append(ids, idsOf(found)...)
	}
	return ids, nil
}

func idsOf(threads []hostthread.Thread) (ids []string) {
	for _, thread := range threads {
		ids = append(ids, thread.ID)
	}
	return ids
}

func placement(
	listed []hostfolder.Folder,
	key string,
) (
	target hostfolder.Folder,
	owner folder.Owner,
	placeable bool,
) {
	target, found := byKey(listed, key)
	owner, owned := folder.ParseKey(key)
	hasPath := target.Spec.Path != nil && *target.Spec.Path != ""
	return target, owner, found && owned && hasPath
}

func foldersUnder(
	listed []hostfolder.Folder,
	key string,
) (keys []string) {
	keys = []string{key}
	for next := 0; next < len(keys); next++ {
		keys = appendNew(keys, userChildren(listed, keys[next]))
	}
	return keys
}

func appendNew(
	keys []string,
	more []string,
) []string {
	for _, key := range more {
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

func userChildren(
	listed []hostfolder.Folder,
	parent string,
) (keys []string) {
	for _, candidate := range listed {
		_, owned := folder.ParseKey(candidate.Spec.Key)
		child := candidate.Spec.Parent != nil && *candidate.Spec.Parent == parent
		if child && !owned {
			keys = append(keys, candidate.Spec.Key)
		}
	}
	return keys
}
