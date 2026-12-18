package slashinventory

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashrow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashtext"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type slashAdapter interface {
	Probe(
		ctx context.Context,
		s *descriptor.SlashCatalogSpec,
		runner probecmd.ModelRunner,
	) (
		slashrow.SlashResult,
		error,
	)
}

func SlashAdapterFor(
	name string,
	paths modelshape.ModelPaths,
) (
	slashAdapter,
	bool,
) {
	switch name {
	case descriptor.CatalogAdapterJSONTextSection:
		return slashtext.SlashTextSection{Paths: paths}, true
	case descriptor.CatalogAdapterJSONInventoryDetails:
		return slashInventoryDetails{paths: paths}, true
	default:
		return nil, false
	}
}
