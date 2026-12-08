package migration

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	pendingProjectPrefix   = "pending:project:"
	pendingRepoPrefix      = "pending:repo:"
	pendingTombstonePrefix = "pending:tombstone:"
)

type pendingPlan struct {
	folders  folderPlan
	projects map[string]domain.Project
	now      time.Time
}

func planPending(
	h home.Home,
	snapshot LegacySnapshot,
	chats []domain.Chat,
	now time.Time,
) (
	items []pendingItem,
	err error,
) {
	folders, err := newFolderPlan(h, snapshot, chats)
	if err != nil {
		return nil, err
	}
	plan := pendingPlan{folders: folders, projects: map[string]domain.Project{}, now: now}
	for _, p := range snapshot.Home.Projects {
		plan.projects[p.ID] = p
	}
	return plan.items()
}

func (p pendingPlan) items() (
	items []pendingItem,
	err error,
) {
	for _, row := range p.folders.snapshot.Rows {
		item, pending, err := p.itemOf(row)
		if err != nil {
			return nil, err
		}
		if pending {
			items = append(items, item)
		}
	}
	return items, nil
}

func (p pendingPlan) itemOf(
	row LegacyRow,
) (
	item pendingItem,
	pending bool,
	err error,
) {
	build, pending := p.builders()[row.Class]
	if !pending {
		return pendingItem{}, false, nil
	}
	item, err = build(row)
	item.counts = withRehung(item.counts, row)
	return item, err == nil, err
}

func (p pendingPlan) builders() (
	byClass map[LegacyClass]func(row LegacyRow) (pendingItem, error),
) {
	return map[LegacyClass]func(row LegacyRow) (pendingItem, error){
		ClassDeletingProject:  p.projectItem,
		ClassDeletingRepo:     p.repoItem,
		ClassDeletedWorkspace: p.tombstoneItem,
	}
}

func (p pendingPlan) projectItem(
	row LegacyRow,
) (
	item pendingItem,
	err error,
) {
	project := p.projects[row.ID]
	key := pendingProjectPrefix + row.ID
	op, err := pendingOperation(p.now, key, spaceDeleteKind(), pendingSubject{space: row.ID, name: project.Name})
	if err != nil {
		return pendingItem{}, err
	}
	return pendingItem{key: key, counts: migrate.Counts{countDeletingProjects: 1}, op: &op}, nil
}

func (p pendingPlan) repoItem(
	row LegacyRow,
) (
	item pendingItem,
	err error,
) {
	key := pendingRepoPrefix + row.ID
	written, err := p.folders.itemOf(row)
	if err != nil {
		return pendingItem{}, err
	}
	if written.folder.ID == "" {
		return skippedPending(key), nil
	}
	name := p.folders.repos[row.ID].Name
	op, err := pendingOperation(p.now, key, repoDeleteKind(), pendingSubject{
		space:  written.folder.Space,
		folder: written.folder.ID,
		name:   name,
	})
	if err != nil {
		return pendingItem{}, err
	}
	written.counts[countDeletingRepos] = 1
	return pendingItem{key: key, counts: written.counts, folder: written, op: &op}, nil
}

func (p pendingPlan) tombstoneItem(
	row LegacyRow,
) (
	item pendingItem,
	err error,
) {
	key := pendingTombstonePrefix + row.ID
	counts := migrate.Counts{countTombstones: 1}
	w := p.folders.works[row.ID]
	written, err := p.folders.itemOf(row)
	if err != nil {
		return pendingItem{}, err
	}
	unwritten := written.folder.ID == ""
	discardsFolder := w.Provisioning == domain.WorkspaceProvisioned && hasOwnPath(w)
	if unwritten || !discardsFolder {
		return pendingItem{key: key, counts: counts}, nil
	}
	written.mint = ""
	written.folder = folder.Restore(written.folder, p.folders.owner, "")
	op, err := pendingOperation(p.now, key, discardKind(), pendingSubject{
		space:  written.folder.Space,
		folder: written.folder.ID,
		name:   written.folder.Style.Label,
	})
	if err != nil {
		return pendingItem{}, err
	}
	counts.Add(countsOf(written, countPathFolders))
	counts[countDiscards] = 1
	return pendingItem{key: key, counts: counts, folder: written, op: &op}, nil
}

func skippedPending(
	key string,
) (
	item pendingItem,
) {
	return pendingItem{key: key, counts: migrate.Counts{countSkipped: 1}}
}
