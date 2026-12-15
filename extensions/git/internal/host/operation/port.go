package operation

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

type Port struct {
	imports Imports
}

func New(imports Imports) *Port {
	return &Port{imports: imports}
}

func (p *Port) Start(
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	operation *Operation,
	err error,
) {
	result := p.imports.Start(kind, label, wit.SomeText[types.FolderKey](folder), wit.Some(thread))
	if failure := result.Err(); failure != nil {
		return nil, wit.Error(*failure)
	}
	handle := *result.OK()
	return &Operation{imports: p.imports, handle: handle, id: p.imports.ID(handle)}, nil
}
