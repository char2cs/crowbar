package drop_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/drop"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/dropfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestDropImpl_CountsWhatItCarriedAndDropped(t *testing.T) {
	h := testutil.FixtureHome(t)
	require.NoError(t, dropfix.RunDrop(t, h, dropfix.DroppedOperations{Rows: dropfix.LegacyOperations()}, dropfix.NewRecordedDrop()))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, setting.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(2), report.Last.Counts["carried_operations"])
	assert.Equal(t, int64(3), report.Last.Counts["dropped_operations"])
}

func TestDropImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	tests := []struct {
		name  string
		arm   func(*dropfix.RecordedDrop)
		cause error
	}{
		{"an operation write fails", func(r *dropfix.RecordedDrop) { r.FailPut = true }, dropfix.ErrDropRefused},
		{"the legacy state cannot be dropped", func(r *dropfix.RecordedDrop) { r.FailLegacy = true }, dropfix.ErrDropLegacy},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			source := dropfix.DroppedOperations{Rows: dropfix.LegacyOperations()}
			written := dropfix.NewRecordedDrop()
			tt.arm(written)

			err := dropfix.RunDrop(t, h, source, written)
			var halt *migratehalt.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, tt.cause.Error())

			require.NoError(t, dropfix.RunDrop(t, h, source, written))

			assert.Len(t, written.Puts, 2)
			assert.Len(t, written.Operations, 2)
			assert.Equal(t, 1, written.Legacy)
		})
	}
}

func TestDropImpl_HaltsWhenTheLegacyStateCannotBeRead(t *testing.T) {
	tests := []struct {
		name        string
		source      dropfix.DroppedOperations
		destination *dropfix.RecordedDrop
		cause       error
	}{
		{"operations unreadable", dropfix.DroppedOperations{Err: dropfix.ErrDropUnread}, dropfix.NewRecordedDrop(), dropfix.ErrDropUnread},
		{"destination unavailable", dropfix.DroppedOperations{}, &dropfix.RecordedDrop{OpenErr: dropfix.ErrDropOpen}, dropfix.ErrDropOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)

			err := dropfix.RunDrop(t, h, tt.source, tt.destination)

			var halt *migratehalt.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, tt.cause.Error())
			assert.Zero(t, tt.destination.Legacy)
		})
	}
}

func TestDropImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := dropfix.NewRecordedDrop()
	impl := drop.Impl(dropfix.DroppedOperations{Rows: dropfix.LegacyOperations()}, written)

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

	require.NoError(t, dropfix.RunDrop(t, h, dropfix.DroppedOperations{}, dropfix.NewRecordedDrop()))

	for _, rel := range place.HandedOffSources() {
		assert.NoFileExists(t, place.Source(h, rel))
	}
}
