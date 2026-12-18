package spaceplan

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/parent"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

const (
	folderKeyPrefix  = "folder:"
	SkippedKeyPrefix = "skipped:"
)

type Folders struct {
	Nodes   map[string]node.Node
	Folders map[string]node.Folder
	Outside map[string]workspace.Repository
}

func FolderItems(
	snapshot snapshotpkg.Snapshot,
	outside map[string]workspace.Repository,
	spaces []string,
) (
	items []Item,
	err error,
) {
	plan, err := PlanUserFolders(snapshot, outside, spaces)
	if err != nil {
		return nil, err
	}
	return append(plan.skipped, orderedFolderItems(plan.rooted)...), nil
}

func PlanUserFolders(
	snapshot snapshotpkg.Snapshot,
	outside map[string]workspace.Repository,
	spaces []string,
) (
	plan userFolderPlan,
	err error,
) {
	sf := Folders{Nodes: map[string]node.Node{}, Folders: map[string]node.Folder{}, Outside: outside}
	for _, t := range snapshot.Trees {
		for id, n := range t.Nodes {
			sf.Nodes[id] = n
		}
		for id, f := range t.Folders {
			sf.Folders[id] = f
		}
	}
	rows := sf.Selected(snapshot.Rows)
	owner := map[string]string{}
	for _, row := range rows {
		if s := sf.SpaceOf(row.ID, row.ProjectID); slices.Contains(spaces, s) {
			owner[row.ID] = s
		}
	}
	parents := parent.NewSpace(snapshot.Home, sf.Nodes, outside, owner)
	var built []Folder
	for _, row := range rows {
		s, placed := owner[row.ID]
		if !placed {
			plan.skipped = append(plan.skipped, skippedItem(row))
			continue
		}
		made, err := sf.build(row, s, parents)
		if err != nil {
			return userFolderPlan{}, err
		}
		built = append(built, made)
	}
	plan.rooted, plan.Beneath = splitBeneathOwned(built)
	return plan, nil
}

func splitBeneathOwned(
	built []Folder,
) (
	rooted []Folder,
	beneath []Folder,
) {
	byID := map[string]folder.Folder{}
	for _, b := range built {
		byID[b.Folder.ID] = b.Folder
	}
	for _, b := range built {
		if hangsFromOwned(b.Folder.ID, byID) {
			beneath = append(beneath, b)
			continue
		}
		rooted = append(rooted, b)
	}
	return rooted, beneath
}

func hangsFromOwned(
	id string,
	byID map[string]folder.Folder,
) (
	owned bool,
) {
	for seen := map[string]struct{}{}; byID[id].Parent != ""; id = byID[id].Parent {
		if _, looped := seen[id]; looped {
			return false
		}
		seen[id] = struct{}{}
		if _, user := byID[byID[id].Parent]; !user {
			return true
		}
	}
	return false
}

func (sf Folders) Selected(
	rows []rowpkg.Row,
) (
	chosen []rowpkg.Row,
) {
	for _, row := range rows {
		_, isFolder := sf.Folders[row.ID]
		_, isNode := sf.Nodes[row.ID]
		userFolder := row.Class == rowpkg.ClassUserFolder && isFolder
		unknown := row.Class == rowpkg.ClassUnknown && isNode
		carried := userFolder || unknown
		if Shown(row.Fate) && carried {
			chosen = append(chosen, row)
		}
	}
	return chosen
}

func (sf Folders) SpaceOf(
	id string,
	project string,
) (
	space string,
) {
	for seen := map[string]struct{}{}; id != ""; id = sf.Nodes[id].ParentID {
		if _, looped := seen[id]; looped {
			break
		}
		seen[id] = struct{}{}
		if _, outside := sf.Outside[id]; outside {
			return id
		}
	}
	return project
}

func (sf Folders) build(
	row rowpkg.Row,
	space string,
	parents parent.Space,
) (
	made Folder,
	err error,
) {
	n := sf.Nodes[row.ID]
	f, err := folder.New(row.ID, space, folder.UserOwner(), "")
	if err != nil {
		return Folder{}, fmt.Errorf("migration: spaces: folder %s: %w", row.ID, err)
	}
	if row.Class != rowpkg.ClassUnknown {
		f.Parent = parents.Of(n, space)
	}
	f.Order = n.Order
	f.Style.Label = cmp.Or(sf.Folders[row.ID].Name, n.Name, row.ID)
	return Folder{Folder: f, unknown: row.Class == rowpkg.ClassUnknown, rehung: row.Fate == rowpkg.FateRehungToRoot}, nil
}

func orderedFolderItems(
	built []Folder,
) (
	items []Item,
) {
	byID := map[string]folder.Folder{}
	for _, b := range built {
		byID[b.Folder.ID] = b.Folder
	}
	depth := map[string]int{}
	for _, b := range built {
		depth[b.Folder.ID] = DepthOf(b.Folder.ID, byID)
	}
	slices.SortFunc(built, func(
		a Folder,
		b Folder,
	) int {
		return cmp.Or(
			cmp.Compare(depth[a.Folder.ID], depth[b.Folder.ID]),
			cmp.Compare(a.Folder.Order, b.Folder.Order),
			cmp.Compare(a.Folder.ID, b.Folder.ID),
		)
	})
	for _, b := range built {
		items = append(items, FolderItemOf(b))
	}
	return items
}

func DepthOf(
	id string,
	byID map[string]folder.Folder,
) (
	depth int,
) {
	for seen := map[string]struct{}{}; byID[id].Parent != ""; id = byID[id].Parent {
		if _, looped := seen[id]; looped {
			break
		}
		seen[id] = struct{}{}
		depth++
	}
	return depth
}

func FolderItemOf(
	b Folder,
) (
	item Item,
) {
	label := count.UserFolders
	if b.unknown {
		label = count.UnknownShape
	}
	counts := migrate.Counts{label: 1}
	if b.rehung {
		counts[rowpkg.CountRehung] = 1
	}
	return Item{
		Key:    folderKeyPrefix + b.Folder.ID,
		Counts: counts,
		Put: func(
			ctx context.Context,
			session Session,
		) error {
			return session.PutFolder(ctx, b.Folder)
		},
	}
}

func skippedItem(
	row rowpkg.Row,
) (
	item Item,
) {
	return Item{Key: SkippedKeyPrefix + row.ID, Counts: rowpkg.WithRehung(migrate.Counts{count.Skipped: 1}, row)}
}
