package permission

import (
	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type SelectionResolver interface {
	Resolve(
		d *spawn.AliasDescriptor,
		selection modelselection.Selection,
	) modelselection.Selection
}
