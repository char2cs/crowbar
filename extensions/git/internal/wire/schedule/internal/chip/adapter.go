package chip

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"

	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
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
	entry, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	entry.Pull = c.pullOf(entry)
	return c.Decorating.Chips(entry, threads)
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
	entry, placed, err := c.checkoutOf(space, key, listed)
	if err != nil || !placed {
		return err
	}
	entry.Pull = domaincheckout.Pull(pull)
	threads, err := c.threadsUnder(listed, key)
	if err != nil {
		return err
	}
	return c.Decorating.Chips(entry, threads)
}

func (c Adapter) Release(thread string) error {
	return c.Decorating.Release(thread)
}

func (c Adapter) checkoutOf(
	space string,
	key string,
	listed row.Tree,
) (
	entry domaincheckout.Checkout,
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
	snap, err := c.Statuses.Read(*target.Spec.Path, place.Base)
	if err != nil {
		return domaincheckout.Checkout{}, false, fmt.Errorf("schedule: status %s: %w", *target.Spec.Path, err)
	}
	place.Branch = snap.Branch
	entry = domaincheckout.Checkout{
		Space:   space,
		Folder:  target.ID,
		Path:    *target.Spec.Path,
		Title:   titleOf(target.Spec.Style),
		Place:   place,
		Added:   snap.Added,
		Deleted: snap.Deleted,
	}
	return entry, true, nil
}

func titleOf(shown style.Style) string {
	if shown.TitleFrom != style.TitleFromLabel {
		return ""
	}
	return shown.Label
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
		var parent checkout.Entry
		parent, err = c.parentCheckout(listed, *target.Spec.Parent)
		place.Parent, place.Base = parent.Branch, parent.Ref()
	}
	return place, err
}

func (c Adapter) parentCheckout(
	listed row.Tree,
	key string,
) (
	at checkout.Entry,
	err error,
) {
	parent, found := listed.ByKey(key)
	path := ""
	if parent.Spec.Path != nil {
		path = *parent.Spec.Path
	}
	owner, owned := domainowner.ParsePlaced(key, path)
	if !found || !owned {
		return checkout.Entry{}, nil
	}
	return c.Branches.CheckoutOf(owner, path, map[string][]checkout.Entry{})
}

func (c Adapter) pullOf(entry domaincheckout.Checkout) domaincheckout.Pull {
	if entry.Place.Branch == "" {
		return domaincheckout.PullNone
	}
	request, _, err := c.Forge.PollOnView(entry.Path, entry.Place.Branch)
	if err != nil || request == nil {
		return domaincheckout.PullNone
	}
	switch pull := domaincheckout.Pull(request.Status); pull {
	case domaincheckout.PullNone, domaincheckout.PullOpen, domaincheckout.PullMerged, domaincheckout.PullClosed:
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
