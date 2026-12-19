package chatledger

import (
	"context"
	"database/sql"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/run"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
)

const PromptsDir = legacydb.PromptsDir

func Impl() (
	impl migrate.Impl,
) {
	return run.Impl()
}

func Plan(
	ctx context.Context,
	env migrate.Env,
) (
	migrate.Plan,
	error,
) {
	return plan.Plan(ctx, env)
}

func Settled(
	marks migrate.Marks,
	notes map[string]migrate.Note,
) (
	settled bool,
) {
	return plan.Settled(marks, notes)
}

func OpenLegacy(
	path string,
) (
	*sql.DB,
	bool,
	error,
) {
	return legacydb.OpenLegacy(path)
}
