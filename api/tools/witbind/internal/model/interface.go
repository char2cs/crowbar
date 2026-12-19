package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
)

type Interface struct {
	ID      string
	Name    string
	Package *Package
	Uses    []Use
	Types   []*Type
	Funcs   []*Func
}

type Use struct {
	Ref   ident.InterfaceRef
	Name  string
	Alias string
	From  *Interface
}
