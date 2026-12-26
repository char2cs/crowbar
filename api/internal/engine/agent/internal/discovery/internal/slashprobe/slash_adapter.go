package slashprobe

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe/slashtext"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func adapterFor(
	name string,
	paths modelshape.Paths,
) (
	slashtext.Section,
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
