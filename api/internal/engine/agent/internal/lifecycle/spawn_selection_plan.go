package lifecycle

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnSelectionPlan interface {
	Steps(
		d *descriptor.Descriptor,
		selection model.Selection,
	) []spawn.Step
	APISteps(
		d *descriptor.Descriptor,
		selection model.Selection,
	) []spawn.Step
	Resolve(
		d *descriptor.Descriptor,
		selection model.Selection,
	) model.Selection
}
