package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain"
)

type waiter struct {
	owner    domain.ExtensionID
	lane     Lane
	granted  chan struct{}
	admitted bool
}
