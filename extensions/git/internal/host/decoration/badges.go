package decoration

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
)

const surfaceBadges = "row.badges"

type Badges interface {
	Set(folder string, items []badge.Badge) error
	Clear(folder string) error
}

type badges struct {
	store surface.Client
}

func NewBadges(imports Imports) Badges {
	return badges{store: surface.Client{Imports: imports}}
}

func (b badges) Set(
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
	return b.store.Set(types.TargetFolder(folder), surfaceBadges, encoded)
}

func (b badges) Clear(folder string) error {
	return b.store.Clear(types.TargetFolder(folder), surfaceBadges)
}
