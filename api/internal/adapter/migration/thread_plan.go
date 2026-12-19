package migration

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

type threadPlan struct {
	folders folderPlan
	rows    map[string]LegacyRow
	chats   []legacyChatRecord
	kept    map[string]string
}

func planThreads(
	h home.Home,
	snapshot LegacySnapshot,
	chats []legacyChatRecord,
) (
	items []threadItem,
	err error,
) {
	folders, err := newFolderPlan(h, snapshot, chats)
	if err != nil {
		return nil, err
	}
	plan := threadPlan{folders: folders, rows: map[string]LegacyRow{}, chats: chats, kept: map[string]string{}}
	for _, row := range snapshot.Rows {
		if row.Class == ClassChat {
			plan.rows[row.ID] = row
		}
	}
	items = plan.admitAll()
	for _, c := range chats {
		if space, written := plan.kept[c.ID]; written {
			items = append(items, plan.itemOf(c, space))
		}
	}
	return plan.ordered(items), nil
}

func (p threadPlan) admitAll() (
	skipped []threadItem,
) {
	for _, c := range p.chats {
		space, reason := p.admit(c)
		if reason != "" {
			skipped = append(skipped, skippedThreadItem(p.rows[c.ID], c.ID, reason))
			continue
		}
		p.kept[c.ID] = space
	}
	return skipped
}

func (p threadPlan) admit(
	c legacyChatRecord,
) (
	space string,
	skipped string,
) {
	row, placed := p.rows[c.ID]
	switch {
	case p.folders.works[c.WorkspaceRef].Status == legacyStatusDeleted:
		return "", countTombstonedChats
	case row.Fate == FateDroppedOrphan:
		return "", countDroppedChats
	case !placed || !shown(row.Fate):
		return "", countUnplacedChats
	}
	space = p.spaceOf(c.ID, row.ProjectID)
	if !slices.Contains(p.folders.spaceIDs, space) {
		return "", countUnplacedChats
	}
	return space, ""
}

func (p threadPlan) itemOf(
	c legacyChatRecord,
	space string,
) (
	item threadItem,
) {
	record := ThreadRecord{
		ID:                      thread.ID(c.ID),
		Space:                   space,
		Title:                   c.Title,
		TitleLocked:             c.TitleLocked,
		CreatedAt:               c.CreatedAt,
		Cwd:                     p.cwdOf(c),
		ProviderID:              c.ProviderID,
		Model:                   c.Model,
		Effort:                  c.Effort,
		PermissionLevel:         c.PermissionLevel,
		PermissionLevelExplicit: c.PermissionLevelExplicit,
		Surface:                 c.Surface,
	}
	return threadItem{
		key:    threadKeyPrefix + c.ID,
		counts: withRehung(migrate.Counts{countThreads: 1, countPlacements: 1}, p.rows[c.ID]),
		write:  ThreadWrite{Record: record, Placement: p.placementOf(c.ID, space)},
	}
}

func (p threadPlan) cwdOf(
	c legacyChatRecord,
) (
	cwd string,
) {
	w, known := p.folders.works[c.WorkspaceRef]
	switch {
	case !known:
		return ""
	case hasOwnPath(w):
		return w.CheckoutPath
	default:
		return p.folders.repos[w.RepositoryID].Path
	}
}

func (p threadPlan) ordered(
	items []threadItem,
) (
	ordered []threadItem,
) {
	depth := map[string]int{}
	for _, item := range items {
		if item.write.Record.ID != "" {
			depth[item.key] = p.depthOf(item.write.Record.ID.String())
		}
	}
	ordered = slices.Clone(items)
	slices.SortStableFunc(ordered, func(
		a threadItem,
		b threadItem,
	) int {
		return cmp.Or(
			cmp.Compare(depth[a.key], depth[b.key]),
			cmp.Compare(a.write.Placement.Order, b.write.Placement.Order),
			cmp.Compare(a.key, b.key),
		)
	})
	return ordered
}

func skippedThreadItem(
	row LegacyRow,
	id string,
	reason string,
) (
	item threadItem,
) {
	return threadItem{key: skippedThreadKeyPrefix + id, counts: withRehung(migrate.Counts{reason: 1}, row)}
}
