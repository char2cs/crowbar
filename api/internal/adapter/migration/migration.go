package migration

import (
	"context"
	"errors"
	"fmt"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

var ErrImportUnavailable = errors.New("migration: the one-shot import of this home is not available in this build")

func Begin(
	ctx context.Context,
	h home.Home,
	opts migrate.Options,
) (
	*migrate.Session,
	error,
) {
	cat, err := Catalog()
	if err != nil {
		return nil, err
	}
	opts.Explain = storesqlite.Explain
	session, err := migrate.Begin(ctx, h, cat, opts)
	if err != nil {
		return nil, fmt.Errorf("migration: begin: %w", err)
	}
	return session, nil
}

func Impls() (
	impls migrate.Impls,
) {
	impls = migrate.Impls{StepLedgerLayout: {Apply: recordLayout}}
	for _, number := range importSteps() {
		impls[number] = migrate.Impl{Apply: importStep}
	}
	return impls
}

func Implemented(
	number int,
) (
	implemented bool,
) {
	return Impls()[number].Apply != nil
}

func recordLayout(
	context.Context,
	migrate.Env,
	*migrate.Checkpoints,
) (
	migrate.Counts,
	error,
) {
	return nil, nil
}

func importStep(
	_ context.Context,
	env migrate.Env,
	_ *migrate.Checkpoints,
) (
	migrate.Counts,
	error,
) {
	present, err := legacyStorePresent(env.Home)
	if err != nil || !present {
		return nil, err
	}
	return nil, ErrImportUnavailable
}
