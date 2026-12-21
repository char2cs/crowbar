package slashtext

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slashrow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type Section interface {
	Probe(
		ctx context.Context,
		s *descriptor.SlashCatalogSpec,
		runner port.ProbeRunner,
	) (
		slashrow.Result,
		error,
	)
}
