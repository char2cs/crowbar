package threadcorpus

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/handoffcorpus"
)

func PlainMove(
	t *testing.T,
	to string,
) []row.Row {
	t.Helper()
	return []row.Row{handoffcorpus.LegacyMoveRow(t, 1, "req", ledgermove.Requested, "", "", to)}
}

func SplitAway(
	t *testing.T,
	h home.Home,
) apply.Routine {
	t.Helper()
	return apply.Routine{Apply: func(
		context.Context,
		migratestep.Env,
		*savepoint.Checkpoints,
	) (
		tally.Counts,
		error,
	) {
		testutil.WriteFile(t, h, "state/store/space.db", "rows")
		return nil, os.Remove(filepath.Join(h.State(), "view.db"))
	}}
}
