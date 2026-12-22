package pendingplan

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	pendingProjectPrefix   = "pending:project:"
	pendingRepoPrefix      = "pending:repo:"
	pendingTombstonePrefix = "pending:tombstone:"
)

type pendingPlan struct {
	folders  folderplan.Plan
	projects map[string]workspace.Project
	now      time.Time
}

func Pending(
	h home.Home,
	snapshot snapshotpkg.Snapshot,
	chats []chat.Record,
	now time.Time,
) (
	items []Item,
	err error,
) {
	folders, err := folderplan.New(h, snapshot, chats)
	if err != nil {
		return nil, err
	}
	plan := pendingPlan{folders: folders, projects: map[string]workspace.Project{}, now: now}
	for _, p := range snapshot.Home.Projects {
		plan.projects[p.ID] = p
	}
	return plan.items()
}

func (p pendingPlan) items() (
	items []Item,
	err error,
) {
	for _, row := range p.folders.Snapshot.Rows {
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
	row rowpkg.Row,
) (
	item Item,
	pending bool,
	err error,
) {
	build, pending := p.builders()[row.Class]
	if !pending {
		return Item{}, false, nil
	}
	item, err = build(row)
	item.Counts = rowpkg.WithRehung(item.Counts, row)
	return item, err == nil, err
}

func (p pendingPlan) builders() (
	byClass map[rowpkg.Class]func(row rowpkg.Row) (Item, error),
) {
	return map[rowpkg.Class]func(row rowpkg.Row) (Item, error){
		rowpkg.ClassDeletingProject:  p.projectItem,
		rowpkg.ClassDeletingRepo:     p.repoItem,
		rowpkg.ClassDeletedWorkspace: p.tombstoneItem,
	}
}

func (p pendingPlan) projectItem(
	row rowpkg.Row,
) (
	item Item,
	err error,
) {
	project := p.projects[row.ID]
	key := pendingProjectPrefix + row.ID
	op, err := pendingOperation(p.now, key, spaceDeleteKind(), pendingSubject{space: row.ID, name: project.Name})
	if err != nil {
		return Item{}, err
	}
	return Item{Key: key, Counts: migratetally.Counts{count.DeletingProjects: 1}, Op: &op}, nil
}

func (p pendingPlan) repoItem(
	row rowpkg.Row,
) (
	item Item,
	err error,
) {
	key := pendingRepoPrefix + row.ID
	written, err := p.folders.ItemOf(row)
	if err != nil {
		return Item{}, err
	}
	if written.Folder.ID == "" {
		return skippedPending(key), nil
	}
	name := p.folders.Repos[row.ID].Name
	op, err := pendingOperation(p.now, key, repoDeleteKind(), pendingSubject{
		space:  written.Folder.Space,
		folder: written.Folder.ID,
		name:   name,
	})
	if err != nil {
		return Item{}, err
	}
	return Item{Key: key, Counts: migratetally.Counts{count.DeletingRepos: 1}, Op: &op}, nil
}

func (p pendingPlan) tombstoneItem(
	row rowpkg.Row,
) (
	item Item,
	err error,
) {
	key := pendingTombstonePrefix + row.ID
	counts := migratetally.Counts{count.Tombstones: 1}
	w := p.folders.Works[row.ID]
	written, err := p.folders.ItemOf(row)
	if err != nil {
		return Item{}, err
	}
	unwritten := written.Folder.ID == ""
	discardsFolder := w.Provisioning == workspace.Provisioned && ownership.HasOwnPath(w)
	if unwritten || !discardsFolder {
		return Item{Key: key, Counts: counts}, nil
	}
	written.Mint = ""
	written.Folder = folder.Restore(written.Folder, p.folders.Owner, "")
	op, err := pendingOperation(p.now, key, discardKind(), pendingSubject{
		space:  written.Folder.Space,
		folder: written.Folder.ID,
		name:   written.Folder.Style.Label,
	})
	if err != nil {
		return Item{}, err
	}
	counts.Add(folderplan.CountsOf(written, count.PathFolders))
	counts[count.Discards] = 1
	return Item{Key: key, Counts: counts, Folder: written, Op: &op}, nil
}

func skippedPending(
	key string,
) (
	item Item,
) {
	return Item{Key: key, Counts: migratetally.Counts{count.Skipped: 1}}
}
