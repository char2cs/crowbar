package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
)

type Handoff interface {
	Attach(
		ctx context.Context,
		threadID string,
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
	) (
		modeldelivery.Plan[*mapping.AliasDescriptor],
		error,
	)
}
