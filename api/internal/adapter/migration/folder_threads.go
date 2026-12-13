package migration

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const mintedThreadPrefix = "owner-"

type folderThreads struct {
	byWorkspace map[string][]legacyChatRecord
}

func newFolderThreads(
	chats []legacyChatRecord,
) (
	threads folderThreads,
) {
	threads = folderThreads{byWorkspace: map[string][]legacyChatRecord{}}
	for _, c := range chats {
		if c.WorkspaceRef != "" {
			threads.byWorkspace[c.WorkspaceRef] = append(threads.byWorkspace[c.WorkspaceRef], c)
		}
	}
	return threads
}

func (t folderThreads) of(
	w legacyWorkspace,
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
	w legacyWorkspace,
) (
	shared bool,
) {
	return w.IsDefault || w.RepositoryID == "" || w.Status == legacyStatusLocked
}

func adoptedOwner(
	rows []legacyChatRecord,
	w legacyWorkspace,
) (
	owner legacyChatRecord,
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
	row legacyChatRecord,
	rows []legacyChatRecord,
	w legacyWorkspace,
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
	row legacyChatRecord,
) func(legacyChatRecord) bool {
	return func(other legacyChatRecord) bool {
		return other.ID == row.ParentID
	}
}

func leadsOwnership(
	c legacyChatRecord,
) (
	leads bool,
) {
	return c.Type == legacyChatTypeLead
}

func preferred(
	challenger legacyChatRecord,
	held legacyChatRecord,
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
