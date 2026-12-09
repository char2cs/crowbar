package discovery

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type slashAdapter interface {
	Probe(
		ctx context.Context,
		s *descriptor.SlashCatalogSpec,
		runner ModelRunner,
	) (
		slashResult,
		error,
	)
}

func slashAdapterFor(
	name string,
	paths ModelPaths,
) (
	slashAdapter,
	bool,
) {
	switch name {
	case descriptor.CatalogAdapterJSONTextSection:
		return slashTextSection{paths: paths}, true
	case descriptor.CatalogAdapterJSONInventoryDetails:
		return slashInventoryDetails{paths: paths}, true
	default:
		return nil, false
	}
}
