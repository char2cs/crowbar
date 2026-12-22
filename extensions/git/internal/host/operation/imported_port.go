package operation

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

func (p *importedPort) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation Operation,
	err error,
) {
	result := p.imports.Start(kind, label, host.SomeText[types.FolderKey](folder), host.Some(thread))
	if failure := result.Err(); failure != nil {
		return nil, host.Error(*failure)
	}
	handle := *result.OK()
	return &importedOperation{imports: p.imports, handle: handle, id: p.imports.ID(handle)}, nil
}
