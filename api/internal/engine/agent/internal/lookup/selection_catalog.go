package lookup

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/permission"
)

type selectionCatalog struct {
	models  func(*descriptor.Descriptor) []string
	efforts func(*descriptor.Descriptor, string) []string
}

func NewSelectionCatalog() permission.SelectionCatalog {
	return selectionCatalog{models: discovery.Models, efforts: discovery.Efforts}
}

func (s selectionCatalog) Models(
	d *descriptor.Descriptor,
) []string {
	return s.models(d)
}

func (s selectionCatalog) Efforts(
	d *descriptor.Descriptor,
	model string,
) []string {
	return s.efforts(d, model)
}
