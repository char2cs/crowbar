package migration

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const mintedThreadPrefix = "owner-"

type folderThreads struct {
	byWorkspace map[string][]domain.Chat
}

func newFolderThreads(
	chats []domain.Chat,
) (
	threads folderThreads,
) {
	threads = folderThreads{byWorkspace: map[string][]domain.Chat{}}
	for _, c := range chats {
		if c.WorkspaceID != "" {
			threads.byWorkspace[c.WorkspaceID] = append(threads.byWorkspace[c.WorkspaceID], c)
		}
	}
	return threads
}

func (t folderThreads) of(
	w domain.Workspace,
) (
	owner domain.ThreadID,
	mint domain.ThreadID,
) {
	rows := t.byWorkspace[w.ID]
	if resolved, found := domain.ResolveOwningChat(rows); found {
		return domain.ThreadID(resolved.ID), ""
	}
	if adopted, found := adoptedOwner(rows, w); found {
		return domain.ThreadID(adopted.ID), ""
	}
	minted := domain.ThreadID(mintedThreadPrefix + w.ID)
	return minted, minted
}

func sharedGround(
	w domain.Workspace,
) (
	shared bool,
) {
	return w.IsDefault || w.RepoID == "" || w.Status == domain.WorkspaceStatusLocked
}

func adoptedOwner(
	rows []domain.Chat,
	w domain.Workspace,
) (
	owner domain.Chat,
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
	row domain.Chat,
	rows []domain.Chat,
	w domain.Workspace,
) (
	eligible bool,
) {
	switch {
	case leadsOwnership(row):
		return true
	case row.WorkspaceID != "" && row.ParentID == row.WorkspaceID:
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
	row domain.Chat,
) func(domain.Chat) bool {
	return func(other domain.Chat) bool {
		return other.ID == row.ParentID
	}
}

func leadsOwnership(
	c domain.Chat,
) (
	leads bool,
) {
	return c.Type == domain.ChatTypeBranch
}

func preferred(
	challenger domain.Chat,
	held domain.Chat,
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
