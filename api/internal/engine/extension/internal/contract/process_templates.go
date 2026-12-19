package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
)

type ProcessTemplates interface {
	Template(
		extension domain.ExtensionID,
		name string,
	) (
		command launch.Command,
		declared bool,
	)
}
