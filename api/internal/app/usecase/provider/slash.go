package provider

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
