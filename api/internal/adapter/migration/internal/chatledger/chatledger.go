package chatledger

import (
	"context"
	"database/sql"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/legacydb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/plan"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/internal/run"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

const PromptsDir = legacydb.PromptsDir

func Impl() (
	impl apply.Routine,
) {
	return run.Impl()
}

func Plan(
	ctx context.Context,
	env step.Env,
) (
	change.Plan,
	error,
) {
	return plan.Plan(ctx, env)
}

func Settled(
	marks tally.Marks,
	notes map[string]tally.Note,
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
