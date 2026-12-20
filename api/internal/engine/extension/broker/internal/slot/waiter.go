package slot

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type waiter struct {
	owner    extension.ID
	lane     Lane
	granted  chan struct{}
	admitted bool
}
