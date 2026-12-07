package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

const spaceKeyPrefix = "space:"

func spaceItems(
	snapshot LegacySnapshot,
	repos []domain.Repository,
) (
	items []spaceItem,
) {
	items = projectItems(snapshot.Home.Projects)
	return append(items, repoItems(repos, snapshot.Home.Projects)...)
}

func projectItems(
	projects []domain.Project,
) (
	items []spaceItem,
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
			migrate.Counts{countSpaces: 1},
		))
	}
	return items
}

func outsideRepos(
	snapshot LegacySnapshot,
) (
	repos []domain.Repository,
) {
	rows := map[string]LegacyRow{}
	for _, row := range snapshot.Rows {
		rows[row.ID] = row
	}
	for _, r := range snapshot.Home.Repos {
		row := rows[r.ID]
		if row.Class == ClassRepoOutsidePath && shown(row.Fate) {
			repos = append(repos, r)
		}
	}
	return repos
}

func repoItems(
	repos []domain.Repository,
	projects []domain.Project,
) (
	items []spaceItem,
) {
	next := 0
	for _, p := range projects {
		next = max(next, p.Order+1)
	}
	for i, r := range repos {
		items = append(items, spaceItemOf(
			space.Space{ID: r.ID, Name: r.Name, Root: r.Path, Order: next + i},
			migrate.Counts{countSpaces: 1, countRepoSpaces: 1},
		))
	}
	return items
}

func shown(
	fate LegacyFate,
) (
	visible bool,
) {
	return fate == FatePlaced || fate == FateRehungToRoot
}

func spaceItemOf(
	s space.Space,
	counts migrate.Counts,
) (
	item spaceItem,
) {
	return spaceItem{
		key:    spaceKeyPrefix + s.ID,
		counts: counts,
		put: func(
			ctx context.Context,
			session SpaceSession,
		) error {
			return session.PutSpace(ctx, s)
		},
	}
}
