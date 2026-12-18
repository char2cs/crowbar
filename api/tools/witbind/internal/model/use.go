package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
)

type Use struct {
	Ref   ident.InterfaceRef
	Name  string
	Alias string
	From  *Interface
}
