package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/callstate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type Contract struct {
	*scope.Builder
	clock  scope.Clock
	ledger keyed.Ledger
}

func New(
	clock scope.Clock,
	ledger keyed.Ledger,
) *Contract {
	return &Contract{Builder: scope.New(clock), clock: clock, ledger: ledger}
}

func (c *Contract) KeyedWrites(
	call domain.IdempotencyKey,
) *keyed.Writes {
	return keyed.NewWrites(c.ledger, call)
}

func (c *Contract) CallState(
	built model.Context,
) *callstate.State {
	return callstate.New(c.KeyedWrites(built.IdempotencyKey), built.Operation)
}

func (c *Contract) PrepareState(
	built model.Context,
) *callstate.State {
	return callstate.NewPrepared(c.KeyedWrites(built.IdempotencyKey), built.Operation)
}

func (c *Contract) Exports(
	instance runtime.Instance,
) *export.Exports {
	return export.New(instance, c, c.clock)
}

func (c *Contract) Migrator(
	pool migrator.Pool,
	storage migrator.Storage,
	swap migrator.Swap,
) *migrator.Migrator {
	return migrator.New(c, pool, storage, swap)
}
