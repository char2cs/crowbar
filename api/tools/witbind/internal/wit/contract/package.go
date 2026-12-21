package contract

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/ident"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

type Package struct {
	ID         ident.PackageID
	Interfaces []*model.Interface
	Worlds     []*World
}
