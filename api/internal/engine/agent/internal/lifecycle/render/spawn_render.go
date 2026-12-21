package render

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type SpawnRender interface {
	Render(
		in environment.Context,
	) (
		tctx template.Values,
		inject bool,
	)
}
