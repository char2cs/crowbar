package slash

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/providerview"
)

type Slash interface {
	SlashCatalog(
		ctx context.Context,
		threadID string,
	) (
		view providerview.SlashCatalogView,
		err error,
	)
	SpaceCatalog(
		ctx context.Context,
		spaceID string,
		providerID string,
	) (
		view providerview.SlashCatalogView,
		err error,
	)
	CheckoutCatalog(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		view providerview.SlashCatalogView,
		err error,
	)
}
