package write

import (
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/internal/declaration"
)

func New(
	store Store,
	resolver declaration.Resolver,
) Writer {
	return &writeService{store: store, resolver: resolver}
}
