package model

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func CheckEffortCatalog(d *spec.Descriptor) error {
	if d.Effort == nil {
		return nil
	}
	if len(d.Effort.Available) == 0 {
		if discoversModels(d) {
			return nil
		}
		return text.Invalid(d.ID, "effort.available declares no models")
	}
	for _, model := range slices.Sorted(maps.Keys(d.Effort.Available)) {
		if err := checkEffortLevels(d.ID, model, d.Effort.Available[model]); err != nil {
			return err
		}
	}
	return nil
}

func discoversModels(d *spec.Descriptor) bool {
	if d.Model == nil {
		return false
	}
	return d.Model.Discover != nil || d.Model.Manifest != nil
}

func checkEffortLevels(
	id string,
	model string,
	levels []string,
) error {
	if len(levels) == 0 {
		return text.Invalid(id, "effort.available[%q] is empty", model)
	}
	for i, level := range levels {
		if level == "" {
			return text.Invalid(id, "effort.available[%q][%d] is empty", model, i)
		}
	}
	return nil
}
