package continuation

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation/internal/role"
)

type Table struct {
	Waiter  role.Waiter
	Settler role.Settler
	Closer  role.Closer
}
