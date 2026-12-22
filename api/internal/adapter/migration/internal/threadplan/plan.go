package threadplan

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chat"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/ownership"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/spaceplan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type threadPlan struct {
	folders folderplan.Plan
	rows    map[string]rowpkg.Row
	chats   []chat.Record
	kept    map[string]string
}

func Threads(
	h home.Home,
	snapshot snapshotpkg.Snapshot,
	chats []chat.Record,
) (
	items []Item,
	err error,
) {
	folders, err := folderplan.New(h, snapshot, chats)
	if err != nil {
		return nil, err
	}
	plan := threadPlan{folders: folders, rows: map[string]rowpkg.Row{}, chats: chats, kept: map[string]string{}}
	for _, row := range snapshot.Rows {
		if row.Class == rowpkg.ClassChat {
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
	skipped []Item,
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
	c chat.Record,
) (
	space string,
	skipped string,
) {
	row, placed := p.rows[c.ID]
	switch {
	case p.folders.Works[c.WorkspaceRef].Status == workspace.StatusDeleted:
		return "", count.TombstonedChats
	case row.Fate == rowpkg.FateDroppedOrphan:
		return "", count.DroppedChats
	case !placed || !spaceplan.Shown(row.Fate):
		return "", count.UnplacedChats
	}
	space = p.spaceOf(c.ID, row.ProjectID)
	if !slices.Contains(p.folders.SpaceIDs, space) {
		return "", count.UnplacedChats
	}
	return space, ""
}

func (p threadPlan) itemOf(
	c chat.Record,
	space string,
) (
	item Item,
) {
	record := Record{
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
	return Item{
		Key:    count.ThreadKeyPrefix + c.ID,
		Counts: rowpkg.WithRehung(migratetally.Counts{count.Threads: 1, count.Placements: 1}, p.rows[c.ID]),
		Write:  Write{Record: record, Placement: p.placementOf(c.ID, space)},
	}
}

func (p threadPlan) cwdOf(
	c chat.Record,
) (
	cwd string,
) {
	w, known := p.folders.Works[c.WorkspaceRef]
	switch {
	case !known:
		return ""
	case ownership.HasOwnPath(w):
		return w.CheckoutPath
	default:
		return p.folders.Repos[w.RepositoryID].Path
	}
}

func (p threadPlan) ordered(
	items []Item,
) (
	ordered []Item,
) {
	depth := map[string]int{}
	for _, item := range items {
		if item.Write.Record.ID != "" {
			depth[item.Key] = p.depthOf(item.Write.Record.ID.String())
		}
	}
	ordered = slices.Clone(items)
	slices.SortStableFunc(ordered, func(
		a Item,
		b Item,
	) int {
		return cmp.Or(
			cmp.Compare(depth[a.Key], depth[b.Key]),
			cmp.Compare(a.Write.Placement.Order, b.Write.Placement.Order),
			cmp.Compare(a.Key, b.Key),
		)
	})
	return ordered
}

func skippedThreadItem(
	row rowpkg.Row,
	id string,
	reason string,
) (
	item Item,
) {
	return Item{Key: count.SkippedThreadKeyPrefix + id, Counts: rowpkg.WithRehung(migratetally.Counts{reason: 1}, row)}
}
