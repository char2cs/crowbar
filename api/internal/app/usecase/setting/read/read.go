package read

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/internal/declaration"
)

func New(
	store Store,
	declarations Declarations,
	core []declaration.Declaration,
) Reader {
	return &readService{
		store:        store,
		declarations: declarations,
		core:         core,
		resolver:     declaration.Resolver{Core: core, Source: declarations},
	}
}
