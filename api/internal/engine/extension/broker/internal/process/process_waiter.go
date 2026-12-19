package process

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type processWaiter struct {
	owner    extension.ID
	lane     processLane
	granted  chan struct{}
	admitted bool
}
