package contract_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

type migrateTrace struct{ steps []string }

type tracePool struct{ trace *migrateTrace }

func (p tracePool) Exclusive(
	ctx context.Context,
	_ extension.ID,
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
	_ extension.ID,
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
	extension.ID,
) (
	restored bool,
	err error,
) {
	s.trace.steps = append(s.trace.steps, "swap")
	return s.restored, s.err
}

func TestMigrate(t *testing.T) {
	errSwap := errors.New("pointer locked")
	guestNo := witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}
	tests := []struct {
		name     string
		result   witabi.Result[witabi.Unit, string]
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
			callErr: budget.ErrWallClock,
			steps:   []string{"exclusive", "begin", "rollback", "released", "swap"},
			is:      budget.ErrWallClock,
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
			instance := &fakeInstance{results: []any{tt.result}, err: tt.callErr}
			migrator := newContract().Migrator(tracePool{trace}, traceStorage{trace}, tt.swap)

			restored, err := migrator.Migrate(context.Background(), contract.ExportMigrateRequest{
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
	instance := &fakeInstance{results: []any{witabi.Result[witabi.Unit, string]{}}}
	migrator := newContract().Migrator(tracePool{trace}, traceStorage{trace}, traceSwap{trace: trace})

	_, err := migrator.Migrate(context.Background(), contract.ExportMigrateRequest{Extension: "git", From: 3, Instance: instance})

	require.NoError(t, err)
	call := instance.calls[0]
	require.Equal(t, "migrate", call.export)
	require.Equal(t, []any{uint32(3)}, call.args)
	require.True(t, call.wasBound)
	require.Equal(t, mustOrigin(t, origin.KindEvent, "migrate"), call.bound.Origin)
	require.Equal(t, idempotency.Key("migrate/3"), call.bound.IdempotencyKey)
	require.Empty(t, call.bound.SpaceID)
	require.Empty(t, call.bound.SpaceRoot)
	require.Empty(t, call.bound.FolderID)
	require.Empty(t, call.bound.ThreadID)
	require.Equal(t, epoch().Add(ceiling.MigrateWallClock), call.deadline)
}
