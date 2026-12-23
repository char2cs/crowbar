package migrator_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/migrator"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/guest"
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
	_ int,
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
			running := newContract().Migrator(tracePool{trace}, traceStorage{trace}, tt.swap)

			restored, err := running.Migrate(context.Background(), migrator.ExportMigrateRequest{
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
	running := newContract().Migrator(tracePool{trace}, traceStorage{trace}, traceSwap{trace: trace})

	_, err := running.Migrate(context.Background(), migrator.ExportMigrateRequest{Extension: "git", From: 3, Instance: instance})

	require.NoError(t, err)
	call := instance.calls[0]
	require.Equal(t, "migrate", call.export)
	require.Equal(t, []any{uint32(3)}, call.args)
	require.True(t, call.wasBound)
	require.Equal(t, mustOrigin(t, event.OriginKindEvent, "migrate"), call.bound.Origin)
	require.Equal(t, idempotency.Key("migrate/3"), call.bound.IdempotencyKey)
	require.Empty(t, call.bound.SpaceID)
	require.Empty(t, call.bound.SpaceRoot)
	require.Empty(t, call.bound.FolderID)
	require.Empty(t, call.bound.ThreadID)
	require.Equal(t, epoch().Add(ceiling.MigrateWallClock), call.deadline)
}

type discardLedger struct{}

func (discardLedger) Replay(
	context.Context,
	keyed.Key,
	[]byte,
) (
	[]byte,
	bool,
	error,
) {
	return nil, false, nil
}

func (discardLedger) Remember(
	context.Context,
	keyed.Key,
	[]byte,
	[]byte,
) error {
	return nil
}

func newContract() contract.Contract {
	return contract.New(fixedClock{now: epoch()}, discardLedger{}, idleLease{}, noIdentifiers{})
}

type fakeInstance struct {
	calls   []recordedCall
	results []any
	err     error
	inspect func(ctx context.Context)
}

func (f *fakeInstance) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call := recordedCall{export: export, args: args}
	call.bound, call.wasBound = bound.Bound(ctx)
	call.deadline, call.hasLimit = ctx.Deadline()
	f.calls = append(f.calls, call)
	if f.inspect != nil {
		f.inspect(ctx)
	}
	return f.results, f.err
}

func (f *fakeInstance) Usage() guest.Usage { return guest.Usage{} }

func (f *fakeInstance) Close(context.Context) error { return nil }

type recordedCall struct {
	export   string
	args     []any
	bound    model.Context
	wasBound bool
	deadline time.Time
	hasLimit bool
}

func mustOrigin(
	t *testing.T,
	kind string,
	name string,
) event.Origin {
	t.Helper()
	source, err := event.NewOrigin(kind, name)
	require.NoError(t, err)
	return source
}

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type idleLease struct{}

func (idleLease) Progress(
	context.Context,
	string,
	*uint8,
	string,
) error {
	return nil
}

func (idleLease) SaveState(
	context.Context,
	string,
	json.RawMessage,
) error {
	return nil
}

func (idleLease) Lapse(
	context.Context,
	string,
	problem.Problem,
) error {
	return nil
}

type noIdentifiers struct{}

func (noIdentifiers) New() string { return "trace" }

func (idleLease) Hold(
	string,
) func() {
	return func() {}
}
