package viewhome

import (
	"context"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const (
	SpacesStep      = 14
	FoldersStep     = 15
	ThreadsStep     = 16
	SplitViewDBStep = 17
	HandOffStep     = 19
)

func SkipStep(
	context.Context,
	migratestep.Env,
	*savepoint.Checkpoints,
) (
	tally.Counts,
	error,
) {
	return nil, nil
}

func RunAll(
	ctx context.Context,
	sess *session.Session,
	impls apply.Routines,
) error {
	if err := sess.RunPreOpen(ctx, impls); err != nil {
		return err
	}
	return sess.RunPostOpen(ctx, impls)
}

func RunSteps(
	t *testing.T,
	h home.Home,
	routines apply.Routines,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Routine{Apply: SkipStep}
	}
	maps.Copy(impls, routines)
	return RunAll(context.Background(), sess, impls)
}
