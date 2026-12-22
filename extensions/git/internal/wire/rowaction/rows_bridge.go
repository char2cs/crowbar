package rowaction

import (
	folderowner "github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	folderstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
)

type rowsBridge struct {
	rows rowaction.Rows
}

func New(rows rowaction.Rows) Bridge {
	return rowsBridge{rows: rows}
}

func (b rowsBridge) Written(folder spec.Folder) {
	written := folder.Spec
	b.offer(rowaction.Facts{
		ID:     folder.ID,
		Key:    written.Key,
		Space:  written.SpaceID,
		Path:   textOf(written.Path),
		Phase:  record.Phase(written.State.Phase),
		Detail: written.State.Detail,
	}, written.Style.Label)
}

func (b rowsBridge) Offer(
	space string,
	stored folderstore.Entry,
) {
	listed := stored.Spec
	b.offer(rowaction.Facts{
		ID:     stored.ID,
		Key:    listed.Key,
		Space:  space,
		Path:   textOf(listed.Path),
		Phase:  listed.State.Phase,
		Detail: listed.State.Detail,
	}, listed.Style.Label)
}

func (b rowsBridge) offer(
	facts rowaction.Facts,
	label string,
) {
	facts.Branch = label
	if owner, found := folderowner.ParseKey(facts.Key); found && owner.Kind == folderowner.KindPlaceholder {
		facts.Branch = owner.Branch
	}
	b.rows.Offer(facts)
}

func textOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
