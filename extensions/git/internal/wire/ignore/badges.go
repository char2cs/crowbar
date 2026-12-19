package ignore

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	hostdecoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/badge"
)

const surfaceBadges = "row.badges"

type Badges struct {
	index   Index
	imports hostdecoration.Imports
}

func NewBadges(
	index Index,
	imports hostdecoration.Imports,
) Badges {
	return Badges{index: index, imports: imports}
}

func (b Badges) Set(
	space string,
	key string,
	badge badge.Badge,
) error {
	id, err := b.idOf(space, key)
	if err != nil {
		return err
	}
	items := cm.ToList([]types.Decoration{types.DecorationBadge(encode(badge))})
	result := b.imports.Set(types.TargetFolder(id), surfaceBadges, items)
	if failure := result.Err(); failure != nil {
		return wit.Error(*failure)
	}
	return nil
}

func (b Badges) Clear(
	space string,
	key string,
) error {
	id, err := b.idOf(space, key)
	if err != nil {
		return err
	}
	result := b.imports.Clear(types.TargetFolder(id), surfaceBadges)
	if failure := result.Err(); failure != nil {
		return wit.Error(*failure)
	}
	return nil
}

func (b Badges) idOf(
	space string,
	key string,
) (
	id string,
	err error,
) {
	listed, err := b.index.List(space)
	if err != nil {
		return "", err
	}
	for _, candidate := range listed {
		if candidate.Spec.Key == key {
			return candidate.ID, nil
		}
	}
	return "", fmt.Errorf("ignore: no folder %s in space %s", key, space)
}

func encode(badge badge.Badge) types.Badge {
	return types.Badge{
		Icon:    cm.Some(badge.Icon),
		Text:    cm.None[string](),
		Tone:    toneOf(badge.Tone),
		Tooltip: cm.Some(badge.Tooltip),
	}
}

func toneOf(name string) types.Tone {
	for tone := types.ToneNeutral; tone <= types.ToneAccent; tone++ {
		if tone.String() == name {
			return tone
		}
	}
	return types.ToneNeutral
}
