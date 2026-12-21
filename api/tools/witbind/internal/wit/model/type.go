package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
)

type Type struct {
	Kind      kind.Kind
	Name      string
	Interface *Interface
	Elem      *Type
	Ok        *Type
	Err       *Type
	Elems     []*Type
	Fields    []Named
	Cases     []Case
	Labels    []string
	Methods   []*Func
}
