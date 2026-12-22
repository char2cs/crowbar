package spaceplan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/count"
	rowpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/row"
	snapshotpkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/snapshot"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"

	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const spaceKeyPrefix = "space:"

func Items(
	snapshot snapshotpkg.Snapshot,
	repos []workspace.Repository,
) (
	items []Item,
) {
	items = projectItems(snapshot.Home.Projects)
	return append(items, repoItems(repos, snapshot.Home.Projects)...)
}

func projectItems(
	projects []workspace.Project,
) (
	items []Item,
) {
	for _, p := range projects {
		items = append(items, spaceItemOf(
			space.Space{
				ID:   p.ID,
				Name: p.Name,
				Root: p.Path,
				Icon: space.Icon{
					Emoji:        p.AvatarEmoji,
					HasImage:     p.AvatarHasIcon,
					ImageVersion: p.AvatarVersion,
				},
				Order: p.Order,
			},
			migratetally.Counts{count.Spaces: 1},
		))
	}
	return items
}

func OutsideRepos(
	snapshot snapshotpkg.Snapshot,
) (
	repos []workspace.Repository,
) {
	rows := map[string]rowpkg.Row{}
	for _, row := range snapshot.Rows {
		rows[row.ID] = row
	}
	for _, r := range snapshot.Home.Repos {
		row := rows[r.ID]
		if row.Class == rowpkg.ClassRepoOutsidePath && Shown(row.Fate) {
			repos = append(repos, r)
		}
	}
	return repos
}

func repoItems(
	repos []workspace.Repository,
	projects []workspace.Project,
) (
	items []Item,
) {
	next := 0
	for _, p := range projects {
		next = max(next, p.Order+1)
	}
	for i, r := range repos {
		items = append(items, spaceItemOf(
			space.Space{ID: r.ID, Name: r.Name, Root: r.Path, Order: next + i},
			migratetally.Counts{count.Spaces: 1, count.RepoSpaces: 1},
		))
	}
	return items
}

func Shown(
	fate rowpkg.Fate,
) (
	visible bool,
) {
	return fate == rowpkg.FatePlaced || fate == rowpkg.FateRehungToRoot
}

func spaceItemOf(
	s space.Space,
	counts migratetally.Counts,
) (
	item Item,
) {
	return Item{
		Key:    spaceKeyPrefix + s.ID,
		Counts: counts,
		Put: func(
			ctx context.Context,
			session Session,
		) error {
			return session.PutSpace(ctx, s)
		},
	}
}
