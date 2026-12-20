package contract

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type World struct {
	ID         string
	Name       string
	Package    ident.PackageID
	Imports    []*model.Interface
	Exports    []*model.Interface
	ImportRefs []ident.InterfaceRef
	ExportRefs []ident.InterfaceRef
}
