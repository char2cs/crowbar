package space

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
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
		return Space{}, host.Error(*failure)
	}
	return decodeSpace(*result.OK()), nil
}

func (p *importedPort) List() (spaces []Space) {
	listed := p.imports.List().Slice()
	spaces = make([]Space, 0, len(listed))
	for _, info := range listed {
		spaces = append(spaces, decodeSpace(info))
	}
	return spaces
}

func decodeSpace(info types.SpaceInfo) Space {
	return Space{ID: info.ID, Name: info.Name, Root: info.Root}
}
