package surface

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type Importing interface {
	Imports(
		owner extension.ID,
		ports ImportPorts,
	) (
		host wit.Imports,
	)
}
