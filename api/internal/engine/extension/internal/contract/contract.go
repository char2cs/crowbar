package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/surface"
)

type Contract struct {
	Scoping   surface.Scoping
	Calling   surface.Calling
	Importing surface.Importing
}

func New(
	clock scope.ContextClock,
	ledger keyed.Ledger,
) Contract {
	assembled := &hub{clock: clock, ledger: ledger}
	return Contract{Scoping: assembled, Calling: assembled, Importing: assembled}
}
