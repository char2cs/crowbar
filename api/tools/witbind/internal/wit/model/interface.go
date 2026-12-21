package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
)

type Interface struct {
	ID      string
	Name    string
	Package ident.PackageID
	Uses    []Use
	Types   []*Type
	Funcs   []*Func
}
