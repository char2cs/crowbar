package thread

import (
	"cmp"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/ownership"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type threadPlan struct {
	folders folderplan.Plan
	rows    map[string]snapshot.Row
	chats   []legacy.ChatRecord
	kept    map[string]string
}

func Threads(
	h home.Home,
	snap snapshot.Snapshot,
	chats []legacy.ChatRecord,
) (
	items []Item,
	err error,
) {
	folders, err := folderplan.New(h, snap, chats)
	if err != nil {
		return nil, err
	}
	plan := threadPlan{folders: folders, rows: map[string]snapshot.Row{}, chats: chats, kept: map[string]string{}}
	for _, row := range snap.Rows {
		if row.Class == snapshot.ClassChat {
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
	c legacy.ChatRecord,
) (
	space string,
	skipped string,
) {
	row, placed := p.rows[c.ID]
	switch {
	case p.folders.Works[c.WorkspaceRef].Status == legacy.StatusDeleted:
		return "", entitycount.TombstonedChats
	case row.Fate == snapshot.FateDroppedOrphan:
		return "", entitycount.DroppedChats
	case !placed || !placement.Shown(row.Fate):
		return "", entitycount.UnplacedChats
	}
	space = p.spaceOf(c.ID, row.ProjectID)
	if !slices.Contains(p.folders.SpaceIDs, space) {
		return "", entitycount.UnplacedChats
	}
	return space, ""
}

func (p threadPlan) itemOf(
	c legacy.ChatRecord,
	space string,
) (
	item Item,
) {
	record := thread.Record{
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
		Key:    entitycount.ThreadKeyPrefix + c.ID,
		Counts: snapshot.WithRehung(migratetally.Counts{entitycount.Threads: 1, entitycount.Placements: 1}, p.rows[c.ID]),
		Write:  intake.ThreadWrite{Record: record, Placement: p.placementOf(c.ID, space)},
	}
}

func (p threadPlan) cwdOf(
	c legacy.ChatRecord,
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
	row snapshot.Row,
	id string,
	reason string,
) (
	item Item,
) {
	return Item{Key: entitycount.SkippedThreadKeyPrefix + id, Counts: snapshot.WithRehung(migratetally.Counts{reason: 1}, row)}
}
