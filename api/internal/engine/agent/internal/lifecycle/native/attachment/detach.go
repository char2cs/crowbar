package attachment

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/binding"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type Detach interface {
	Detach(
		ctx context.Context,
		hold lease.Hold,
		runner model.Runner,
		view binding.AttachedView[*spawn.AliasDescriptor],
	) error
}
