package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func checkModelCatalog(d *spec.Descriptor) error {
	if d.Model == nil {
		return nil
	}
	if sourceCount(d.Model) > 1 {
		return invalid(d.ID, "model.available, model.discover, and model.manifest are mutually exclusive")
	}
	if idSplitBroken(d.Model.IDSplit) {
		return invalid(d.ID, "model.id_split needs a sep and two distinct names")
	}
	for i, id := range d.Model.Available {
		if id == "" {
			return invalid(d.ID, "model.available[%d] is empty", i)
		}
	}
	return nil
}

func sourceCount(model *spec.ModelSpec) (sources int) {
	if len(model.Available) > 0 {
		sources++
	}
	if model.Discover != nil {
		sources++
	}
	if model.Manifest != nil {
		sources++
	}
	return sources
}

func idSplitBroken(split *spec.ModelIDSplit) bool {
	if split == nil {
		return false
	}
	if split.Sep == "" || len(split.Names) != 2 {
		return true
	}
	return split.Names[0] == split.Names[1]
}
