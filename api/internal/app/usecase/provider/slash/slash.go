package slash

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Slash interface {
	SlashCatalog(
		ctx context.Context,
		threadID string,
	) (
		view model.ProviderSlashCatalogView,
		err error,
	)
}

func New(
	source SlashSource,
) Slash {
	return &slashService{slash: source}
}
