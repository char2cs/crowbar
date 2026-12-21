package slash

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Source interface {
	SlashCatalog(
		ctx context.Context,
		threadID string,
	) (
		catalog agent.SlashCatalog,
		err error,
	)
}
