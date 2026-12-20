package reading

import (
	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
)

func New(
	store Store,
	declarations Declarations,
	core []settingdeclaration.Declaration,
) Reader {
	return &readService{
		store:        store,
		declarations: declarations,
		core:         core,
		resolver:     settingdeclaration.Resolver{Core: core, Source: declarations},
	}
}
