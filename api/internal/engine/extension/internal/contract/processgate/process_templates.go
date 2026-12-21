package processgate

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

type ProcessTemplates interface {
	Template(
		extension extension.ID,
		name string,
	) (
		command launch.Command,
		declared bool,
	)
}
