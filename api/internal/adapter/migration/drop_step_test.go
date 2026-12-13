package migration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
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
	rows []legacyOperation
	err  error
}

func (d droppedOperations) Operations(
	context.Context,
	home.Home,
) (
	[]legacyOperation,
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
	DropSession,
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

func legacyOperations() []legacyOperation {
	return []legacyOperation{
		{
			ID: "failed-push", Kind: "git.push", Label: "Push feat", ProjectID: "p1",
			Subject: legacyEntityRef{Kind: legacyEntityChat, ID: "c1"},
			State:   legacyOpFailed, Error: dropFailure(), Version: 3, CreatedAt: dropMoment(), UpdatedAt: dropMoment().Add(time.Minute),
			Items: []legacyOperationItem{{
				Ref: legacyEntityRef{Kind: "workspace", ID: "w1"}, Label: "feat", State: legacyOpFailed, Error: dropFailure(),
			}},
		},
		{ID: "failed-future-kind", Kind: "forge.merge", Label: "Merge", ProjectID: "p2", State: legacyOpFailed, Error: dropFailure()},
		{ID: "dismissed", Kind: "git.fetch", ProjectID: "p1", State: legacyOpFailed, Dismissed: true},
		{ID: "succeeded", Kind: "git.pull", ProjectID: "p1", State: "succeeded"},
		{ID: "running", Kind: "git.merge", ProjectID: "p1", State: "running"},
	}
}

func runDrop(
	t *testing.T,
	h home.Home,
	source DropSource,
	destination DropDestination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := Impls(ImplArgs{})
	for number := range impls {
		impls[number] = migrate.Impl{Apply: skipStep}
	}
	impls[StepSplitViewDB] = splitAway(t, h)
	impls[StepDrop] = DropImpl(source, destination)
	return RunAll(context.Background(), sess, impls)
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

	cat, err := Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, Implemented, migrate.Options{})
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
	impl := DropImpl(droppedOperations{rows: legacyOperations()}, written)

	counts, err := impl.Apply(context.Background(), migrate.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.puts)
	assert.Zero(t, written.legacy)
}

func TestDropImpl_RemovesTheSourcesTheHandOffReadsOnceItIsDone(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/events/agent_chat.db", "rows")
	testutil.WriteFile(t, h, "state/store/agent_chat.db", "rows")

	require.NoError(t, runDrop(t, h, droppedOperations{}, newRecordedDrop()))

	for _, rel := range handedOffSources() {
		assert.NoFileExists(t, sourcePath(h, rel))
	}
}
