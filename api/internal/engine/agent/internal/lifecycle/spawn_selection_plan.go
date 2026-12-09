package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnSelectionPlan interface {
	Steps(
		d *spawn.AliasDescriptor,
		selection model.Selection,
	) []spawn.Step
	APISteps(
		d *spawn.AliasDescriptor,
		selection model.Selection,
	) []spawn.Step
	Resolve(
		d *spawn.AliasDescriptor,
		selection model.Selection,
	) model.Selection
}
