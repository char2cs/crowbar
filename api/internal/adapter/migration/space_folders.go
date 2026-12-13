package migration

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

const (
	folderKeyPrefix  = "folder:"
	skippedKeyPrefix = "skipped:"
)

type spaceFolders struct {
	nodes   map[string]tree.Node
	folders map[string]tree.Folder
	outside map[string]legacyRepository
}

func folderItems(
	snapshot LegacySnapshot,
	outside map[string]legacyRepository,
	spaces []string,
) (
	items []spaceItem,
	err error,
) {
	plan, err := planUserFolders(snapshot, outside, spaces)
	if err != nil {
		return nil, err
	}
	return append(plan.skipped, orderedFolderItems(plan.rooted)...), nil
}

func planUserFolders(
	snapshot LegacySnapshot,
	outside map[string]legacyRepository,
	spaces []string,
) (
	plan userFolderPlan,
	err error,
) {
	sf := spaceFolders{nodes: map[string]tree.Node{}, folders: map[string]tree.Folder{}, outside: outside}
	for _, t := range snapshot.Trees {
		for id, n := range t.Nodes {
			sf.nodes[id] = n
		}
		for id, f := range t.Folders {
			sf.folders[id] = f
		}
	}
	rows := sf.selected(snapshot.Rows)
	owner := map[string]string{}
	for _, row := range rows {
		if s := sf.spaceOf(row.ID, row.ProjectID); slices.Contains(spaces, s) {
			owner[row.ID] = s
		}
	}
	parents := newSpaceParents(snapshot.Home, sf.nodes, outside, owner)
	var built []spaceFolder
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
	plan.rooted, plan.beneath = splitBeneathOwned(built)
	return plan, nil
}

func splitBeneathOwned(
	built []spaceFolder,
) (
	rooted []spaceFolder,
	beneath []spaceFolder,
) {
	byID := map[string]folder.Folder{}
	for _, b := range built {
		byID[b.folder.ID] = b.folder
	}
	for _, b := range built {
		if hangsFromOwned(b.folder.ID, byID) {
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

func (sf spaceFolders) selected(
	rows []LegacyRow,
) (
	chosen []LegacyRow,
) {
	for _, row := range rows {
		_, isFolder := sf.folders[row.ID]
		_, isNode := sf.nodes[row.ID]
		userFolder := row.Class == ClassUserFolder && isFolder
		unknown := row.Class == ClassUnknown && isNode
		carried := userFolder || unknown
		if shown(row.Fate) && carried {
			chosen = append(chosen, row)
		}
	}
	return chosen
}

func (sf spaceFolders) spaceOf(
	id string,
	project string,
) (
	space string,
) {
	for seen := map[string]struct{}{}; id != ""; id = sf.nodes[id].ParentID {
		if _, looped := seen[id]; looped {
			break
		}
		seen[id] = struct{}{}
		if _, outside := sf.outside[id]; outside {
			return id
		}
	}
	return project
}

func (sf spaceFolders) build(
	row LegacyRow,
	space string,
	parents spaceParents,
) (
	made spaceFolder,
	err error,
) {
	n := sf.nodes[row.ID]
	f, err := folder.New(row.ID, space, folder.UserOwner(), "")
	if err != nil {
		return spaceFolder{}, fmt.Errorf("migration: spaces: folder %s: %w", row.ID, err)
	}
	if row.Class != ClassUnknown {
		f.Parent = parents.of(n, space)
	}
	f.Order = n.Order
	f.Style.Label = cmp.Or(sf.folders[row.ID].Name, n.Name, row.ID)
	return spaceFolder{folder: f, unknown: row.Class == ClassUnknown, rehung: row.Fate == FateRehungToRoot}, nil
}

func orderedFolderItems(
	built []spaceFolder,
) (
	items []spaceItem,
) {
	byID := map[string]folder.Folder{}
	for _, b := range built {
		byID[b.folder.ID] = b.folder
	}
	depth := map[string]int{}
	for _, b := range built {
		depth[b.folder.ID] = depthOf(b.folder.ID, byID)
	}
	slices.SortFunc(built, func(
		a spaceFolder,
		b spaceFolder,
	) int {
		return cmp.Or(
			cmp.Compare(depth[a.folder.ID], depth[b.folder.ID]),
			cmp.Compare(a.folder.Order, b.folder.Order),
			cmp.Compare(a.folder.ID, b.folder.ID),
		)
	})
	for _, b := range built {
		items = append(items, folderItemOf(b))
	}
	return items
}

func depthOf(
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

func folderItemOf(
	b spaceFolder,
) (
	item spaceItem,
) {
	label := countUserFolders
	if b.unknown {
		label = countUnknownShape
	}
	counts := migrate.Counts{label: 1}
	if b.rehung {
		counts[countRehung] = 1
	}
	return spaceItem{
		key:    folderKeyPrefix + b.folder.ID,
		counts: counts,
		put: func(
			ctx context.Context,
			session SpaceSession,
		) error {
			return session.PutFolder(ctx, b.folder)
		},
	}
}

func skippedItem(
	row LegacyRow,
) (
	item spaceItem,
) {
	return spaceItem{key: skippedKeyPrefix + row.ID, counts: withRehung(migrate.Counts{countSkipped: 1}, row)}
}
