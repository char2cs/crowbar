package slashprobe

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe/slashtext"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slashrow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type slashAdapter interface {
	Probe(
		ctx context.Context,
		s *descriptor.SlashCatalogSpec,
		runner port.ProbeRunner,
	) (
		slashrow.Result,
		error,
	)
}

func SlashAdapterFor(
	name string,
	paths modelshape.Paths,
) (
	slashAdapter,
	bool,
) {
	switch name {
	case descriptor.CatalogAdapterJSONTextSection:
		return slashtext.NewSection(paths), true
	case descriptor.CatalogAdapterJSONInventoryDetails:
		return details{paths: paths}, true
	default:
		return nil, false
	}
}
