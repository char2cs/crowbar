package ownership

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/domain"
)

const mintedThreadPrefix = "owner-"

type Threads struct {
	byWorkspace map[string][]chat.Record
}

func NewFolderThreads(
	chats []chat.Record,
) (
	threads Threads,
) {
	threads = Threads{byWorkspace: map[string][]chat.Record{}}
	for _, c := range chats {
		if c.WorkspaceRef != "" {
			threads.byWorkspace[c.WorkspaceRef] = append(threads.byWorkspace[c.WorkspaceRef], c)
		}
	}
	return threads
}

func (t Threads) Of(
	w workspace.Workspace,
) (
	owner domain.ThreadID,
	mint domain.ThreadID,
) {
	rows := t.byWorkspace[w.ID]
	if resolved, found := resolveOwningChat(rows); found {
		return domain.ThreadID(resolved.ID), ""
	}
	if adopted, found := adoptedOwner(rows, w); found {
		return domain.ThreadID(adopted.ID), ""
	}
	minted := domain.ThreadID(mintedThreadPrefix + w.ID)
	return minted, minted
}

func sharedGround(
	w workspace.Workspace,
) (
	shared bool,
) {
	return w.IsDefault || w.RepositoryID == "" || w.Status == workspace.StatusLocked
}

func adoptedOwner(
	rows []chat.Record,
	w workspace.Workspace,
) (
	owner chat.Record,
	found bool,
) {
	for _, row := range rows {
		outranks := !found || preferred(row, owner)
		if candidate(row, rows, w) && outranks {
			owner, found = row, true
		}
	}
	return owner, found
}

func candidate(
	row chat.Record,
	rows []chat.Record,
	w workspace.Workspace,
) (
	eligible bool,
) {
	switch {
	case leadsOwnership(row):
		return true
	case row.WorkspaceRef != "" && row.ParentID == row.WorkspaceRef:
		return false
	case row.ParentID != "" && slices.ContainsFunc(rows, isParentOf(row)):
		return false
	case sharedGround(w) && (row.Title != "" || row.TitleLocked):
		return false
	default:
		return true
	}
}

func isParentOf(
	row chat.Record,
) func(chat.Record) bool {
	return func(other chat.Record) bool {
		return other.ID == row.ParentID
	}
}

func leadsOwnership(
	c chat.Record,
) (
	leads bool,
) {
	return c.Type == chat.TypeLead
}

func preferred(
	challenger chat.Record,
	held chat.Record,
) (
	wins bool,
) {
	if leadsOwnership(held) != leadsOwnership(challenger) {
		return leadsOwnership(challenger)
	}
	if order := challenger.CreatedAt.Compare(held.CreatedAt); order != 0 {
		return order < 0
	}
	return challenger.ID < held.ID
}
