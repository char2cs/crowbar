package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"go.bytecodealliance.org/cm"
)

const surfaceBadges = "row.badges"

type Badges struct {
	store client
}

func NewBadges(imports Imports) Badges {
	return Badges{store: client{imports: imports}}
}

func (b Badges) Set(
	folder string,
	items []lock.Badge,
) error {
	encoded := make([]types.Decoration, 0, len(items))
	for _, item := range items {
		badge := types.Badge{
			Icon:    textOf(item.Icon),
			Text:    cm.None[string](),
			Tone:    types.ToneNeutral,
			Tooltip: cm.None[string](),
			Lead:    item.Lead,
		}
		encoded = append(encoded, types.DecorationBadge(badge))
	}
	return b.store.set(types.TargetFolder(folder), surfaceBadges, encoded)
}

func (b Badges) Clear(folder string) error {
	return b.store.clear(types.TargetFolder(folder), surfaceBadges)
}
