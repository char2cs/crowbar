package launch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SpawnLauncher interface {
	Run(
		ctx context.Context,
		prepared flow.Prepared,
		assembled flow.Assembled,
	) (
		runnerID string,
		err error,
	)
	Carried(
		selection modelselection.Selection,
		d *spawn.AliasDescriptor,
		steps func(*spawn.AliasDescriptor, modelselection.Selection) []spawn.Step,
	) (
		carried modelselection.Selection,
	)
}
