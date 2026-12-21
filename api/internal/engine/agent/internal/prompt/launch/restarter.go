package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Restarter interface {
	Require(
		ctx context.Context,
		threadID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) error
	Selection(
		ctx context.Context,
		threadID string,
		live model.Runner,
		d *mapping.AliasDescriptor,
	) (
		bool,
		error,
	)
}
