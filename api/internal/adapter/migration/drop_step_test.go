package migration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var (
	errDropRefused = errors.New("destination refused the operation")
	errDropUnread  = errors.New("operations unreadable")
	errDropOpen    = errors.New("destination unavailable")
	errDropLegacy  = errors.New("legacy state is locked")
)

func dropMoment() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

func dropFailure() *problem.Problem {
	return &problem.Problem{Code: problem.Internal, Message: "push rejected"}
}

type droppedOperations struct {
	rows []domain.Operation
	err  error
}

func (d droppedOperations) Operations(
	context.Context,
	home.Home,
) (
	[]domain.Operation,
	error,
) {
	return d.rows, d.err
}

type recordedDrop struct {
	operations map[string]operation.Operation
	puts       []string
	legacy     int
	failPut    bool
	failLegacy bool
	openErr    error
	closed     int
}

func newRecordedDrop() *recordedDrop {
	return &recordedDrop{operations: map[string]operation.Operation{}}
}

func (r *recordedDrop) Open(
	context.Context,
	home.Home,
) (
	migration.DropSession,
	error,
) {
	return r, r.openErr
}

func (r *recordedDrop) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	if r.failPut {
		r.failPut = false
		return errDropRefused
	}
	r.puts = append(r.puts, op.ID)
	r.operations[op.ID] = op
	return nil
}

func (r *recordedDrop) DropLegacy(
	context.Context,
) error {
	if r.failLegacy {
		r.failLegacy = false
		return errDropLegacy
	}
	r.legacy++
	return nil
}

func (r *recordedDrop) Close() error {
	r.closed++
	return nil
}

func legacyOperations() []domain.Operation {
	return []domain.Operation{
		{
			ID: "failed-push", Kind: domain.OpGitPush, Label: "Push feat", ProjectID: "p1",
			Subject: domain.EntityRef{Kind: domain.EntityChat, ID: "c1"},
			State:   domain.OpFailed, Error: dropFailure(), Version: 3, CreatedAt: dropMoment(), UpdatedAt: dropMoment().Add(time.Minute),
			Items: []domain.OperationItem{{
				Ref: domain.EntityRef{Kind: domain.EntityWorkspace, ID: "w1"}, Label: "feat", State: domain.OpFailed, Error: dropFailure(),
			}},
		},
		{ID: "failed-future-kind", Kind: "forge.merge", Label: "Merge", ProjectID: "p2", State: domain.OpFailed, Error: dropFailure()},
		{ID: "dismissed", Kind: domain.OpGitFetch, ProjectID: "p1", State: domain.OpFailed, Dismissed: true},
		{ID: "succeeded", Kind: domain.OpGitPull, ProjectID: "p1", State: domain.OpSucceeded},
		{ID: "running", Kind: domain.OpGitMerge, ProjectID: "p1", State: domain.OpRunning},
	}
}

func runDrop(
	t *testing.T,
	h home.Home,
	source migration.DropSource,
	destination migration.DropDestination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[migration.StepSplitViewDB] = splitAway(t, h)
	impls[migration.StepDrop] = migration.DropImpl(source, destination)
	return migration.RunAll(context.Background(), sess, impls)
}

func carriedBy(
	written *recordedDrop,
	label string,
) (
	op operation.Operation,
	found bool,
) {
	for _, candidate := range written.operations {
		if candidate.Label == label {
			return candidate, true
		}
	}
	return operation.Operation{}, false
}

func TestDropImpl_CountsWhatItCarriedAndDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	require.NoError(t, runDrop(t, h, droppedOperations{rows: legacyOperations()}, newRecordedDrop()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(2), report.Last.Counts["carried_operations"])
	assert.Equal(t, int64(3), report.Last.Counts["dropped_operations"])
}

func TestDropImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	tests := []struct {
		name  string
		arm   func(*recordedDrop)
		cause error
	}{
		{"an operation write fails", func(r *recordedDrop) { r.failPut = true }, errDropRefused},
		{"the legacy state cannot be dropped", func(r *recordedDrop) { r.failLegacy = true }, errDropLegacy},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			source := droppedOperations{rows: legacyOperations()}
			written := newRecordedDrop()
			tt.arm(written)

			err := runDrop(t, h, source, written)
			var halt *migrate.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, tt.cause.Error())

			require.NoError(t, runDrop(t, h, source, written))

			assert.Len(t, written.puts, 2)
			assert.Len(t, written.operations, 2)
			assert.Equal(t, 1, written.legacy)
		})
	}
}

func TestDropImpl_HaltsWhenTheLegacyStateCannotBeRead(t *testing.T) {
	tests := []struct {
		name        string
		source      droppedOperations
		destination *recordedDrop
		cause       error
	}{
		{"operations unreadable", droppedOperations{err: errDropUnread}, newRecordedDrop(), errDropUnread},
		{"destination unavailable", droppedOperations{}, &recordedDrop{openErr: errDropOpen}, errDropOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)

			err := runDrop(t, h, tt.source, tt.destination)

			var halt *migrate.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, tt.cause.Error())
			assert.Zero(t, tt.destination.legacy)
		})
	}
}

func TestDropImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := newRecordedDrop()
	impl := migration.DropImpl(droppedOperations{rows: legacyOperations()}, written)

	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.puts)
	assert.Zero(t, written.legacy)
}
