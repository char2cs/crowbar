package surface

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
)

type importedClient struct {
	imports Imports
}

func New(imports Imports) Client {
	return importedClient{imports: imports}
}

func (c importedClient) Get(
	target types.Target,
	surface string,
) []types.Decoration {
	return c.imports.Get(target, surface).Slice()
}

func (c importedClient) Set(
	target types.Target,
	surface string,
	items []types.Decoration,
) error {
	return settle(c.imports.Set(target, surface, cm.ToList(items)))
}

func (c importedClient) Clear(
	target types.Target,
	surface string,
) error {
	return settle(c.imports.Clear(target, surface))
}

func settle(settled outcome) error {
	if failure := settled.Err(); failure != nil {
		return host.Error(*failure)
	}
	return nil
}
