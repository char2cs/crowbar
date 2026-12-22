package spaceplan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const spaceKeyPrefix = "space:"

func Items(
	snap snapshot.Snapshot,
	repos []legacy.Repository,
) (
	items []Item,
) {
	items = projectItems(snap.Home.Projects)
	return append(items, repoItems(repos, snap.Home.Projects)...)
}

func projectItems(
	projects []legacy.Project,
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
			migratetally.Counts{entitycount.Spaces: 1},
		))
	}
	return items
}

func OutsideRepos(
	snap snapshot.Snapshot,
) (
	repos []legacy.Repository,
) {
	rows := map[string]snapshot.Row{}
	for _, row := range snap.Rows {
		rows[row.ID] = row
	}
	for _, r := range snap.Home.Repos {
		row := rows[r.ID]
		if row.Class == snapshot.ClassRepoOutsidePath && Shown(row.Fate) {
			repos = append(repos, r)
		}
	}
	return repos
}

func repoItems(
	repos []legacy.Repository,
	projects []legacy.Project,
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
			migratetally.Counts{entitycount.Spaces: 1, entitycount.RepoSpaces: 1},
		))
	}
	return items
}

func Shown(
	fate snapshot.Fate,
) (
	visible bool,
) {
	return fate == snapshot.FatePlaced || fate == snapshot.FateRehungToRoot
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
