package adapter

import (
	"go.bytecodealliance.org/cm"

	badge "github.com/char2cs/crowbar/extensions/git/internal/lock/badge"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
)

const surfaceBadges = "row.badges"

type Badges struct {
	Store surface.Client
}

func (b Badges) Set(
	folder string,
	items []badge.Badge,
) error {
	encoded := make([]types.Decoration, 0, len(items))
	for _, item := range items {
		badge := types.Badge{
			Icon:    option.TextOf(item.Icon),
			Text:    cm.None[string](),
			Tone:    types.ToneNeutral,
			Tooltip: cm.None[string](),
			Lead:    item.Lead,
		}
		encoded = append(encoded, types.DecorationBadge(badge))
	}
	return b.Store.Set(types.TargetFolder(folder), surfaceBadges, encoded)
}

func (b Badges) Clear(folder string) error {
	return b.Store.Clear(types.TargetFolder(folder), surfaceBadges)
}
