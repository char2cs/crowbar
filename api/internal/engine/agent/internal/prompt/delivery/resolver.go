package delivery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
)

type Resolver interface {
	Resolve(
		ctx context.Context,
		threadID string,
		providerID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) (
		planned modeldelivery.Plan[*mapping.AliasDescriptor],
		err error,
	)
}
