package adapter

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
)

const BadgesSurface = "row.badges"

type badges struct {
	decorations *fake.Decorations
}

func NewBadges(host *fake.Decorations) badge.Badges {
	return badges{decorations: host}
}

func FolderTarget(id string) fake.Target {
	return fake.Target{Kind: fake.TargetFolder, ID: id}
}

func (a badges) Set(
	folder string,
	items []badge.Badge,
) error {
	var shown []fake.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, fake.Decoration{Badge: &fake.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(FolderTarget(folder), BadgesSurface, shown)
}

func (a badges) Clear(folder string) error {
	return a.decorations.Clear(FolderTarget(folder), BadgesSurface)
}
