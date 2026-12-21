package migratetest_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/savepoint"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

func TestNoPostOpen_RunsNoStep(t *testing.T) {
	ran := false
	impls := migrateapply.Impls{1: {Apply: func(
		context.Context,
		step.Env,
		*savepoint.Checkpoints,
	) (
		migratetally.Counts,
		error,
	) {
		ran = true
		return nil, nil
	}}}

	require.NoError(t, migratetest.NoPostOpen().RunPostOpen(context.Background(), impls))

	assert.False(t, ran)
}

func TestApplied_ReadsWhatTheEngineRecorded(t *testing.T) {
	h := testutil.FixtureHome(t)
	assert.Empty(t, migratetest.Applied(t, h), "a home no run touched has no ledger")

	cat, err := migrate.NewCatalog(step.Step{
		Number: 1, Name: "one", Phase: step.PreOpen,
		Plan: func(
			context.Context,
			step.Env,
		) (
			change.Plan,
			error,
		) {
			return change.Plan{}, nil
		},
	})
	require.NoError(t, err)
	sess, err := migrate.Begin(context.Background(), h, cat, setting.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })
	require.NoError(t, sess.RunPreOpen(context.Background(), migrateapply.Impls{1: {
		Apply: func(
			context.Context,
			step.Env,
			*savepoint.Checkpoints,
		) (
			migratetally.Counts,
			error,
		) {
			return migratetally.Counts{"rows": 2}, nil
		},
	}}))

	assert.Equal(t, map[int][]migratetally.Counts{1: {{"rows": 2}}}, migratetest.Applied(t, h))
}
