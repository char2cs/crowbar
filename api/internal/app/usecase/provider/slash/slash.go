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
}
