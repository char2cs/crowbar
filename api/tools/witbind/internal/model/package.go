package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
)

type Package struct {
	ID         ident.PackageID
	Interfaces []*Interface
	Worlds     []*World
}

type World struct {
	ID         string
	Name       string
	Package    *Package
	Imports    []*Interface
	Exports    []*Interface
	ImportRefs []ident.InterfaceRef
	ExportRefs []ident.InterfaceRef
}
