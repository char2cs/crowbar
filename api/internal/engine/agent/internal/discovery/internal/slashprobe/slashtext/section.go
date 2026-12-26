package slashtext

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slashrow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

type Section interface {
	Probe(
		ctx context.Context,
		s *descriptor.SlashCatalogSpec,
		runner process.Probe,
	) (
		slashrow.Result,
		error,
	)
}
