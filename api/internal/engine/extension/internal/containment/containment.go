package containment

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment/internal/role"
)

type Containment struct {
	Runner role.Runner
	Status role.Status
}
