package spawnstep

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	modelspawn "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
)

type SpawnSelectionPlan interface {
	Steps(
		d *descriptor.Descriptor,
		selection modelselection.Selection,
	) []modelspawn.Step
	APISteps(
		d *descriptor.Descriptor,
		selection modelselection.Selection,
	) []modelspawn.Step
	Resolve(
		d *descriptor.Descriptor,
		selection modelselection.Selection,
	) modelselection.Selection
}
