package migrationhost

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/undolog"
)

type Transaction interface {
	Transact(
		ctx context.Context,
		extension domain.ExtensionID,
		run func(ctx context.Context) error,
	) error
}
type transaction struct {
	handoff Store
}

func NewTransaction(
	handoff Store,
) Transaction {
	return &transaction{handoff: handoff}
}

func (t *transaction) Transact(
	ctx context.Context,
	extension domain.ExtensionID,
	run func(ctx context.Context) error,
) error {
	journal := undolog.New(extension)
	err := run(undolog.With(ctx, journal))
	if err == nil {
		err = t.handoff.Discard(ctx, extension)
	}
	if err == nil {
		return nil
	}
	return errors.Join(err, journal.Rollback(context.WithoutCancel(ctx)))
}
