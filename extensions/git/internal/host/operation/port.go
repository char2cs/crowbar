package operation

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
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
	result := p.imports.Start(kind, label, someKey(folder), some(thread))
	if failure := result.Err(); failure != nil {
		return nil, decodeError(*failure)
	}
	handle := *result.OK()
	return &Operation{imports: p.imports, handle: handle, id: p.imports.ID(handle)}, nil
}

func some(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func someKey(key *string) cm.Option[types.FolderKey] {
	if key == nil {
		return cm.None[types.FolderKey]()
	}
	return cm.Some(types.FolderKey(*key))
}
