package drop_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture/spacefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	legacyoperation "github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestDropImpl_CountsWhatItCarriedAndDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	require.NoError(t, RunDrop(t, h, DroppedOperations{Rows: LegacyOperations()}, NewRecordedDrop()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(2), report.Last.Counts["carried_operations"])
	assert.Equal(t, int64(3), report.Last.Counts["dropped_operations"])
}

func TestDropImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	tests := []struct {
		name  string
		arm   func(*RecordedDrop)
		cause error
	}{
		{"an operation write fails", func(r *RecordedDrop) { r.FailPut = true }, ErrDropRefused},
		{"the legacy state cannot be dropped", func(r *RecordedDrop) { r.FailLegacy = true }, ErrDropLegacy},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			source := DroppedOperations{Rows: LegacyOperations()}
			written := NewRecordedDrop()
			tt.arm(written)

			err := RunDrop(t, h, source, written)
			var halt *migratehalt.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, tt.cause.Error())

			require.NoError(t, RunDrop(t, h, source, written))

			assert.Len(t, written.Puts, 2)
			assert.Len(t, written.Operations, 2)
			assert.Equal(t, 1, written.Legacy)
		})
	}
}

func TestDropImpl_HaltsWhenTheLegacyStateCannotBeRead(t *testing.T) {
	tests := []struct {
		name        string
		source      DroppedOperations
		destination *RecordedDrop
		cause       error
	}{
		{"operations unreadable", DroppedOperations{Err: ErrDropUnread}, NewRecordedDrop(), ErrDropUnread},
		{"destination unavailable", DroppedOperations{}, &RecordedDrop{OpenErr: ErrDropOpen}, ErrDropOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)

			err := RunDrop(t, h, tt.source, tt.destination)

			var halt *migratehalt.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, tt.cause.Error())
			assert.Zero(t, tt.destination.Legacy)
		})
	}
}

func TestDropImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := NewRecordedDrop()
	impl := drop.Impl(DroppedOperations{Rows: LegacyOperations()}, written)

	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.Puts)
	assert.Zero(t, written.Legacy)
}

func TestDropImpl_RemovesTheSourcesTheHandOffReadsOnceItIsDone(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/events/agent_chat.db", "rows")
	testutil.WriteFile(t, h, "state/store/agent_chat.db", "rows")

	require.NoError(t, RunDrop(t, h, DroppedOperations{}, NewRecordedDrop()))

	for _, rel := range location.HandedOffSources() {
		assert.NoFileExists(t, location.Source(h, rel))
	}
}

var (
	ErrDropRefused = errors.New("destination refused the operation")
	ErrDropUnread  = errors.New("operations unreadable")
	ErrDropOpen    = errors.New("destination unavailable")
	ErrDropLegacy  = errors.New("legacy state is locked")
)

func DropMoment() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

func DropFailure() *problem.Problem {
	return &problem.Problem{Code: problem.Internal, Message: "push rejected"}
}

func NewRecordedDrop() *RecordedDrop {
	return &RecordedDrop{Operations: map[string]operation.Operation{}}
}

func LegacyOperations() []legacyoperation.Operation {
	return []legacyoperation.Operation{
		{
			ID: "failed-push", Kind: "git.push", Label: "Push feat", ProjectID: "p1",
			Subject: legacyoperation.EntityRef{Kind: legacyoperation.EntityChat, ID: "c1"},
			State:   legacyoperation.Failed, Error: DropFailure(), Version: 3, CreatedAt: DropMoment(), UpdatedAt: DropMoment().Add(time.Minute),
			Items: []legacyoperation.Item{{
				Ref: legacyoperation.EntityRef{Kind: "workspace", ID: "w1"}, Label: "feat", State: legacyoperation.Failed, Error: DropFailure(),
			}},
		},
		{ID: "failed-future-kind", Kind: "forge.merge", Label: "Merge", ProjectID: "p2", State: legacyoperation.Failed, Error: DropFailure()},
		{ID: "dismissed", Kind: "git.fetch", ProjectID: "p1", State: legacyoperation.Failed, Dismissed: true},
		{ID: "succeeded", Kind: "git.pull", ProjectID: "p1", State: "succeeded"},
		{ID: "running", Kind: "git.merge", ProjectID: "p1", State: "running"},
	}
}

func RunDrop(
	t *testing.T,
	h home.Home,
	source legacyoperation.Source,
	destination drop.Destination,
) error {
	t.Helper()
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	defer func() { require.NoError(t, sess.Close()) }()
	impls := migration.Impls(migration.ImplArgs{})
	for number := range impls {
		impls[number] = apply.Routine{Apply: spacefix.SkipStep}
	}
	impls[catalog.SplitViewDB] = movefix.SplitAway(t, h)
	impls[catalog.Drop] = drop.Impl(source, destination)
	return fixture.RunAll(context.Background(), sess, impls)
}

func CarriedBy(
	written *RecordedDrop,
	label string,
) (
	op operation.Operation,
	found bool,
) {
	for _, candidate := range written.Operations {
		if candidate.Label == label {
			return candidate, true
		}
	}
	return operation.Operation{}, false
}

type DroppedOperations struct {
	Rows []legacyoperation.Operation
	Err  error
}

func (d DroppedOperations) Operations(
	context.Context,
	home.Home,
) (
	[]legacyoperation.Operation,
	error,
) {
	return d.Rows, d.Err
}

type RecordedDrop struct {
	Operations map[string]operation.Operation
	Puts       []string
	Legacy     int
	FailPut    bool
	FailLegacy bool
	OpenErr    error
	Closed     int
}

func (r *RecordedDrop) Open(
	context.Context,
	home.Home,
) (
	drop.Session,
	error,
) {
	return r, r.OpenErr
}

func (r *RecordedDrop) PutOperation(
	_ context.Context,
	op operation.Operation,
) error {
	if r.FailPut {
		r.FailPut = false
		return ErrDropRefused
	}
	r.Puts = append(r.Puts, op.ID)
	r.Operations[op.ID] = op
	return nil
}

func (r *RecordedDrop) DropLegacy(
	context.Context,
) error {
	if r.FailLegacy {
		r.FailLegacy = false
		return ErrDropLegacy
	}
	r.Legacy++
	return nil
}

func (r *RecordedDrop) Close() error {
	r.Closed++
	return nil
}

func TestCarriedBy(t *testing.T) {
	tests := map[string]struct {
		label string
		id    string
		found bool
	}{
		"recorded label": {label: "Push feat", id: "failed-push", found: true},
		"other label":    {label: "Merge", found: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			written := NewRecordedDrop()
			written.Operations["failed-push"] = operation.Operation{ID: "failed-push", Label: "Push feat"}

			op, found := CarriedBy(written, tt.label)

			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.id, string(op.ID))
		})
	}
}

func TestLegacyOperations_AreDatedAtTheDropMoment(t *testing.T) {
	ops := LegacyOperations()

	assert.NotEmpty(t, ops)
	assert.True(t, DropMoment().Equal(ops[0].CreatedAt))
	assert.Equal(t, "push rejected", DropFailure().Message)
}
