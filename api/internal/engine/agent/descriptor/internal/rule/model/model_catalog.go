package model

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/modelspec"
)

func CheckModelCatalog(d *spec.Descriptor) error {
	if d.Model == nil {
		return nil
	}
	if sourceCount(d.Model) > 1 {
		return text.Invalid(d.ID, "model.available, model.discover, and model.manifest are mutually exclusive")
	}
	if idSplitBroken(d.Model.IDSplit) {
		return text.Invalid(d.ID, "model.id_split needs a sep and two distinct names")
	}
	for i, id := range d.Model.Available {
		if id == "" {
			return text.Invalid(d.ID, "model.available[%d] is empty", i)
		}
	}
	return nil
}

func sourceCount(models *modelspec.Spec) (sources int) {
	if len(models.Available) > 0 {
		sources++
	}
	if models.Discover != nil {
		sources++
	}
	if models.Manifest != nil {
		sources++
	}
	return sources
}

func idSplitBroken(split *modelspec.IDSplit) bool {
	if split == nil {
		return false
	}
	if split.Sep == "" || len(split.Names) != 2 {
		return true
	}
	return split.Names[0] == split.Names[1]
}
