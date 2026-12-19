package containment

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

const safeModeExits = 3

func Decide(
	exits []SafemodeExit,
) []extension.ID {
	if len(exits) < safeModeExits {
		return nil
	}
	latest := exits[len(exits)-safeModeExits:]
	common := slices.Clone(latest[0].Blamed)
	for _, exit := range latest[1:] {
		common = slices.DeleteFunc(common, func(id extension.ID) bool {
			return !slices.Contains(exit.Blamed, id)
		})
	}
	slices.Sort(common)
	return slices.Compact(common)
}
