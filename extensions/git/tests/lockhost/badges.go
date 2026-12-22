package lockhost

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
)

const BadgesSurface = "row.badges"

type badges struct {
	decorations *decoration.Fake
}

func NewBadges(host *decoration.Fake) badge.Store {
	return badges{decorations: host}
}

func (a badges) Set(
	listed string,
	items []badge.Badge,
) error {
	var shown []decoration.Decoration
	for _, item := range items {
		icon := item.Icon
		shown = append(shown, decoration.Decoration{Badge: &decoration.Badge{Icon: &icon, Lead: item.Lead}})
	}
	return a.decorations.Set(FolderTarget(listed), BadgesSurface, shown)
}

func (a badges) Clear(listed string) error {
	return a.decorations.Clear(FolderTarget(listed), BadgesSurface)
}

func FolderTarget(id string) view.Target {
	return view.Target{Kind: view.TargetFolder, ID: id}
}

func LockBadge() []decoration.Decoration {
	icon := "lock-fill"
	return []decoration.Decoration{{Badge: &decoration.Badge{Icon: &icon, Lead: true}}}
}
