package writing

import (
	"github.com/char2cs/crowbar/api/internal/app/model/settingdeclaration"
)

func New(
	store Store,
	resolver settingdeclaration.Resolver,
) Writer {
	return &writeService{store: store, resolver: resolver}
}
