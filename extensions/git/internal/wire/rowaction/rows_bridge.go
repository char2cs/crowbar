package rowaction

import (
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderrepo "github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type rowsBridge struct {
	rows rowaction.Rows
}

func New(rows rowaction.Rows) Bridge {
	return rowsBridge{rows: rows}
}

func (b rowsBridge) Written(folder spec.Folder) {
	written := folder.Spec
	b.rows.Offer(branched(rowaction.Facts{
		ID:     folder.ID,
		Key:    written.Key,
		Space:  written.SpaceID,
		Path:   textOf(written.Path),
		Phase:  record.Phase(written.State.Phase),
		Detail: written.State.Detail,
	}, written.Style.Label))
}

func (b rowsBridge) Offer(
	space string,
	stored folderstore.Entry,
) {
	b.rows.Offer(factsOf(space, stored))
}

func (b rowsBridge) OfferListed(
	space string,
	stored folderstore.Entry,
	worktrees []folderrepo.Worktree,
) {
	entries := make([]checkout.Entry, 0, len(worktrees))
	for _, listed := range worktrees {
		entries = append(entries, checkout.Entry{Path: listed.Path, Branch: listed.Branch, Prunable: listed.Prunable})
	}
	b.rows.OfferListed(factsOf(space, stored), entries)
}

func factsOf(
	space string,
	stored folderstore.Entry,
) rowaction.Facts {
	listed := stored.Spec
	return branched(rowaction.Facts{
		ID:     stored.ID,
		Key:    listed.Key,
		Space:  space,
		Path:   textOf(listed.Path),
		Phase:  listed.State.Phase,
		Detail: listed.State.Detail,
	}, listed.Style.Label)
}

func branched(
	facts rowaction.Facts,
	label string,
) rowaction.Facts {
	facts.Branch = label
	if owner, found := folderowner.ParsePlaced(facts.Key, facts.Path); found && owner.Kind == folderowner.KindPlaceholder {
		facts.Branch = owner.Branch
	}
	return facts
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
