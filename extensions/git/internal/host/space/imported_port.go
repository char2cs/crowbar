package space

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"
)

type importedPort struct {
	imports Imports
}

func New(imports Imports) Port {
	return &importedPort{imports: imports}
}

func (p *importedPort) Get(id string) (
	space Space,
	err error,
) {
	result := p.imports.Get(id)
	if failure := result.Err(); failure != nil {
		return Space{}, host.Error(p.imports.Release, *failure)
	}
	return decodeSpace(p.imports.Release, *result.OK()), nil
}

func (p *importedPort) List() (spaces []Space) {
	return handover.Records(p.imports.Release, p.imports.List(), decodeSpace)
}

func decodeSpace(
	release handover.Release,
	info types.SpaceInfo,
) Space {
	return Space{ID: handover.Text(release, info.ID), Name: handover.Text(release, info.Name), Root: handover.Text(release, info.Root)}
}
