package render

import (
	"context"

	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnPlanner interface {
	Build(
		ctx context.Context,
		d *spawn.AliasDescriptor,
		tctx template.Values,
		steps []spawn.Step,
		attachArgv []string,
	) (
		plan *modelspawn.Plan,
		err error,
	)
}
