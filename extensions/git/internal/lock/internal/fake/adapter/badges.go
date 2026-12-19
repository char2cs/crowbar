package adapter

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
)

const BadgesSurface = "row.badges"

type badges struct {
	decorations *decoration.Decorations
}

func NewBadges(host *decoration.Decorations) badge.Badges {
	return badges{decorations: host}
}

func FolderTarget(id string) view.Target {
	return view.Target{Kind: view.TargetFolder, ID: id}
}

func (a badges) Set(
	folder string,
	items []badge.Badge,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, decoration.Decoration{Badge: &decoration.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(FolderTarget(folder), BadgesSurface, shown)
}

func (a badges) Clear(folder string) error {
	return a.decorations.Clear(FolderTarget(folder), BadgesSurface)
}
