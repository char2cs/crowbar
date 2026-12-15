package decoration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"go.bytecodealliance.org/cm"
)

type client struct {
	imports Imports
}

func (c client) get(
	target types.Target,
	surface string,
) []types.Decoration {
	return c.imports.Get(target, surface).Slice()
}

func (c client) set(
	target types.Target,
	surface string,
	items []types.Decoration,
) error {
	return settle(c.imports.Set(target, surface, cm.ToList(items)))
}

func (c client) clear(
	target types.Target,
	surface string,
) error {
	return settle(c.imports.Clear(target, surface))
}

func settle(settled outcome) error {
	if failure := settled.Err(); failure != nil {
		return guest.ErrorOf(*failure)
	}
	return nil
}
