package process

import "github.com/char2cs/crowbar/api/internal/domain"

type processWaiter struct {
	owner    domain.ExtensionID
	lane     processLane
	granted  chan struct{}
	admitted bool
}
