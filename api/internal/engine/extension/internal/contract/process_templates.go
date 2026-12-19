package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

type ProcessTemplates interface {
	Template(
		extension extension.ID,
		name string,
	) (
		command broker.Command,
		declared bool,
	)
}
