package render

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type SpawnRender interface {
	Render(
		in spawnsite.SpawnContext,
	) (
		tctx template.Values,
		inject bool,
	)
}
