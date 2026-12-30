package containment

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment/internal/supervisor"
)

type Containment struct {
	Runner supervisor.Runner
	Status supervisor.Status
	Tries  supervisor.Tries
}
