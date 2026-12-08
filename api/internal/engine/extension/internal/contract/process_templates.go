package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

type ProcessTemplates interface {
	Template(
		extension domain.ExtensionID,
		name string,
	) (
		command broker.Command,
		declared bool,
	)
}
