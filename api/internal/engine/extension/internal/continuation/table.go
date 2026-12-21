package continuation

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/continuation/internal/port"
)

type Table struct {
	Waiter  port.Waiter
	Settler port.Settler
	Closer  port.Closer
}
