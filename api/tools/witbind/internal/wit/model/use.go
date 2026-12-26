package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
)

type Use struct {
	Ref   ident.InterfaceRef
	Name  string
	Alias string
	From  *Interface
}

func (u Use) LocalName() string {
	if u.Alias != "" {
		return u.Alias
	}
	return u.Name
}
