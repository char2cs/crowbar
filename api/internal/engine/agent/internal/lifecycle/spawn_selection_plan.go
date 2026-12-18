package lifecycle

import (
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnSelectionPlan interface {
	Steps(
		d *spawn.AliasDescriptor,
		selection modelselection.Selection,
	) []spawn.Step
	APISteps(
		d *spawn.AliasDescriptor,
		selection modelselection.Selection,
	) []spawn.Step
	Resolve(
		d *spawn.AliasDescriptor,
		selection modelselection.Selection,
	) modelselection.Selection
}
