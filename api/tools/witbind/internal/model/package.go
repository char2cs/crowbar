package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/ident"
)

type Package struct {
	ID         ident.PackageID
	Interfaces []*Interface
	Worlds     []*World
}
