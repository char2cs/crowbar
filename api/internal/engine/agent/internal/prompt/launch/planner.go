package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
)

type Planner interface {
	Plan(
		ctx context.Context,
		threadID string,
		d *mapping.AliasDescriptor,
	) (
		modeldelivery.SessionLaunch,
		error,
	)
}
