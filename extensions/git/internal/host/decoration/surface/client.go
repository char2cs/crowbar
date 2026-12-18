package surface

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

type Client struct {
	Imports Imports
}

func (c Client) Get(
	target types.Target,
	surface string,
) []types.Decoration {
	return c.Imports.Get(target, surface).Slice()
}

func (c Client) Set(
	target types.Target,
	surface string,
	items []types.Decoration,
) error {
	return settle(c.Imports.Set(target, surface, cm.ToList(items)))
}

func (c Client) Clear(
	target types.Target,
	surface string,
) error {
	return settle(c.Imports.Clear(target, surface))
}

func settle(settled outcome) error {
	if failure := settled.Err(); failure != nil {
		return wit.Error(*failure)
	}
	return nil
}
