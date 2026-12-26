package modelcatalog

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Selection struct {
	Model           string
	Effort          string
	PermissionLevel string
}

func Models(d *descriptor.Descriptor) []string {
	if d == nil || d.Model == nil {
		return nil
	}
	return append([]string(nil), d.Model.Available...)
}

func Efforts(
	d *descriptor.Descriptor,
	model string,
) []string {
	if d == nil || d.Effort == nil {
		return nil
	}
	if levels, ok := d.Effort.Available[model]; ok {
		return append([]string(nil), levels...)
	}
	fallback := d.Effort.Available[descriptor.EffortFallbackKey]
	return append([]string(nil), fallback...)
}

func Steps(
	d *descriptor.Descriptor,
	sel Selection,
) (out []descriptor.InjectStep) {
	if d == nil {
		return nil
	}
	if sel.Model != "" && d.Model != nil {
		out = append(out, descriptor.CloneSteps(d.Model.Apply)...)
	}
	if sel.Effort != "" && d.Effort != nil {
		out = append(out, descriptor.CloneSteps(d.Effort.Apply)...)
	}
	return append(out, permissionSteps(d, sel.PermissionLevel)...)
}

func APISteps(
	d *descriptor.Descriptor,
	sel Selection,
) (out []descriptor.InjectStep) {
	if d == nil {
		return nil
	}
	if sel.Model != "" && d.Model != nil {
		out = append(out, descriptor.CloneSteps(d.Model.APIApply)...)
	}
	if sel.Effort != "" && d.Effort != nil {
		out = append(out, descriptor.CloneSteps(d.Effort.APIApply)...)
	}
	return out
}

func RestartRequired(
	d *descriptor.Descriptor,
	launched Selection,
	desired Selection,
) bool {
	if d == nil {
		return false
	}
	return modelRestarts(d, launched, desired) ||
		effortRestarts(d, launched, desired) ||
		permissionRestarts(d, launched, desired)
}

func permissionSteps(
	d *descriptor.Descriptor,
	level string,
) []descriptor.InjectStep {
	if level == "" || d.PermissionLevels == nil {
		return nil
	}
	lvl, ok := d.PermissionLevels.Levels[level]
	if !ok {
		return nil
	}
	return descriptor.CloneSteps(lvl.Apply)
}

func modelRestarts(
	d *descriptor.Descriptor,
	launched Selection,
	desired Selection,
) bool {
	return launched.Model != desired.Model && d.Model != nil &&
		d.Model.Strategy == descriptor.DeliveryRestartTUI
}

func effortRestarts(
	d *descriptor.Descriptor,
	launched Selection,
	desired Selection,
) bool {
	return launched.Effort != desired.Effort && d.Effort != nil &&
		d.Effort.Strategy == descriptor.DeliveryRestartTUI
}

func permissionRestarts(
	d *descriptor.Descriptor,
	launched Selection,
	desired Selection,
) bool {
	return launched.PermissionLevel != desired.PermissionLevel &&
		d.PermissionLevels != nil &&
		d.PermissionLevels.Strategy == descriptor.DeliveryRestartTUI
}
