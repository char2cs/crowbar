package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/binding"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
)

type Contract struct {
	Scoping   binding.Scoping
	Calling   binding.Calling
	Importing binding.Importing
}

func New(
	clock scope.ContextClock,
	ledger keyed.Ledger,
) Contract {
	assembled := &hub{clock: clock, ledger: ledger}
	return Contract{Scoping: assembled, Calling: assembled, Importing: assembled}
}
