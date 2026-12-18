package migrator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/export/exporttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope/scopetest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type migrateTrace struct{ steps []string }

type tracePool struct{ trace *migrateTrace }

func (p tracePool) Exclusive(
	ctx context.Context,
	_ domain.ExtensionID,
	run func(ctx context.Context) error,
) error {
	p.trace.steps = append(p.trace.steps, "exclusive")
	err := run(ctx)
	p.trace.steps = append(p.trace.steps, "released")
	return err
}

type traceStorage struct{ trace *migrateTrace }

func (s traceStorage) Transact(
	ctx context.Context,
	_ domain.ExtensionID,
	run func(ctx context.Context) error,
) error {
	s.trace.steps = append(s.trace.steps, "begin")
	if err := run(ctx); err != nil {
		s.trace.steps = append(s.trace.steps, "rollback")
		return err
	}
	s.trace.steps = append(s.trace.steps, "commit")
	return nil
}

type traceSwap struct {
	trace    *migrateTrace
	restored bool
	err      error
}

func (s traceSwap) Restore(
	context.Context,
	domain.ExtensionID,
) (
	restored bool,
	err error,
) {
	s.trace.steps = append(s.trace.steps, "swap")
	return s.restored, s.err
}

func TestMigrate(t *testing.T) {
	errSwap := errors.New("pointer locked")
	guestNo := runtime.Result[runtime.Unit, string]{Err: "bad schema", Failed: true}
	tests := []struct {
		name     string
		result   runtime.Result[runtime.Unit, string]
		callErr  error
		swap     traceSwap
		steps    []string
		restored bool
		is       error
	}{
		{
			name:  "commits and keeps the new version",
			steps: []string{"exclusive", "begin", "commit", "released"},
		},
		{
			name:     "a guest failure rolls storage back and swaps to the previous version",
			result:   guestNo,
			swap:     traceSwap{restored: true},
			steps:    []string{"exclusive", "begin", "rollback", "released", "swap"},
			restored: true,
			is:       fault.ErrFailed,
		},
		{
			name:    "a trap rolls back and reports no previous version",
			callErr: runtime.ErrWallClock,
			steps:   []string{"exclusive", "begin", "rollback", "released", "swap"},
			is:      runtime.ErrWallClock,
		},
		{
			name:   "a swap failure is reported with the migrate failure",
			result: guestNo,
			swap:   traceSwap{err: errSwap},
			steps:  []string{"exclusive", "begin", "rollback", "released", "swap"},
			is:     errSwap,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trace := &migrateTrace{}
			tt.swap.trace = trace
			instance := &exporttest.FakeInstance{Results: []any{tt.result}, Err: tt.callErr}
			migrating := scopetest.NewContract().Migrator(tracePool{trace}, traceStorage{trace}, tt.swap)

			restored, err := migrating.Migrate(context.Background(), migrator.Request{
				Extension: "git",
				From:      3,
				Instance:  instance,
			})

			require.ErrorIs(t, err, tt.is)
			require.Equal(t, tt.restored, restored)
			require.Equal(t, tt.steps, trace.steps)
		})
	}
}

func TestMigrateRunsUnderTheEngineContext(t *testing.T) {
	trace := &migrateTrace{}
	instance := &exporttest.FakeInstance{Results: []any{runtime.Result[runtime.Unit, string]{}}}
	migrating := scopetest.NewContract().Migrator(tracePool{trace}, traceStorage{trace}, traceSwap{trace: trace})

	_, err := migrating.Migrate(context.Background(), migrator.Request{Extension: "git", From: 3, Instance: instance})

	require.NoError(t, err)
	call := instance.Calls[0]
	require.Equal(t, "migrate", call.Export)
	require.Equal(t, []any{uint32(3)}, call.Args)
	require.True(t, call.WasBound)
	require.Equal(t, scopetest.MustOrigin(t, domain.OriginKindEvent, "migrate"), call.Bound.Origin)
	require.Equal(t, domain.IdempotencyKey("migrate/3"), call.Bound.IdempotencyKey)
	require.Empty(t, call.Bound.SpaceID)
	require.Empty(t, call.Bound.SpaceRoot)
	require.Empty(t, call.Bound.FolderID)
	require.Empty(t, call.Bound.ThreadID)
	require.Equal(t, scopetest.Epoch().Add(ceiling.MigrateWallClock), call.Deadline)
}
