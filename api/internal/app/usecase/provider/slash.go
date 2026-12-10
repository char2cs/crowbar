package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Slash interface {
	SlashCatalog(
		ctx context.Context,
		threadID string,
	) (
		catalog agent.SlashCatalog,
		err error,
	)
}
