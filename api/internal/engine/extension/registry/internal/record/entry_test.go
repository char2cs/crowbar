package record_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

func TestNew_StartsInstalledAndOff(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))

	assert.Zero(t, got.StorageVersion)
	assert.Equal(t, record.DesiredDisabled, got.Desired)
	assert.Equal(t, record.StateOff, got.State)
	assert.Equal(t, record.Release{Version: "1.0.0", Digest: "a"}, got.Current)
}

func TestFailed_RecordsTheReason(t *testing.T) {
	got := record.Failed("quill", "bad digest")

	assert.Equal(t, record.StateQueueFailed, got.State)
	assert.Equal(t, "bad digest", got.Reason)
	assert.Empty(t, got.Current.Version)
}

func TestRecord_EnableAndDisable(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))

	require.NoError(t, got.Enable())
	assert.Equal(t, record.DesiredEnabled, got.Desired)
	assert.Equal(t, record.StateIdle, got.State)

	require.NoError(t, got.Enable())
	assert.Equal(t, record.StateIdle, got.State)

	require.NoError(t, got.Move(record.StateRunning))
	require.NoError(t, got.Disable())
	assert.Equal(t, record.DesiredDisabled, got.Desired)
	assert.Equal(t, record.StateOff, got.State)

	require.NoError(t, got.Disable())
	assert.Equal(t, record.StateOff, got.State)
}

func TestRecord_EnableRefusedWhenNeedsNewer(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))
	got.StorageVersion = 2
	got.CheckStorage(1)

	err := got.Enable()

	require.ErrorIs(t, err, fault.ErrInvalid)
	assert.Equal(t, record.DesiredDisabled, got.Desired)
}

func TestRecord_CheckStorage(t *testing.T) {
	tests := []struct {
		name    string
		desired record.Desired
		stored  int
		bundled int
		want    record.State
		reason  string
	}{
		{"stored equal", record.DesiredDisabled, 1, 1, record.StateOff, ""},
		{"stored higher", record.DesiredDisabled, 2, 1, record.StateNeedsNewerCrowbar, "needs a newer Crowbar"},
		{"stored higher while enabled", record.DesiredEnabled, 2, 1, record.StateNeedsNewerCrowbar, "needs a newer Crowbar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := record.New(candidate("1.0.0", "a"))
			got.Desired = tt.desired
			got.StorageVersion = tt.stored

			got.CheckStorage(tt.bundled)

			assert.Equal(t, tt.want, got.State)
			assert.Equal(t, tt.reason, got.Reason)
		})
	}
}

func TestRecord_CheckStorage_NewerEngineBringsItBack(t *testing.T) {
	tests := []struct {
		name    string
		desired record.Desired
		want    record.State
	}{
		{"was off", record.DesiredDisabled, record.StateOff},
		{"was on", record.DesiredEnabled, record.StateIdle},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := record.New(candidate("1.0.0", "a"))
			got.Desired = tt.desired
			got.StorageVersion = 2
			got.CheckStorage(1)

			got.CheckStorage(2)

			assert.Equal(t, tt.want, got.State)
			assert.Empty(t, got.Reason)
		})
	}
}

func TestRecord_StageKeepsOldVersionAndState(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))
	require.NoError(t, got.Enable())

	require.NoError(t, got.Stage(candidate("1.1.0", "b")))

	assert.Equal(t, record.Version("1.0.0"), got.Current.Version)
	assert.Equal(t, record.StateIdle, got.State)
	require.NotNil(t, got.Staged)
	assert.Equal(t, record.Version("1.1.0"), got.Staged.Version)
}

func TestRecord_StageAndUpgradeRefuseWhatIsNotAnUpdate(t *testing.T) {
	tests := []struct {
		name    string
		offered record.Candidate
		wantErr error
	}{
		{"same release", candidate("1.0.0", "a"), fault.ErrInvalid},
		{"downgrade", candidate("0.9.0", "a"), record.ErrDowngrade},
		{"digest mismatch", candidate("1.0.0", "z"), record.ErrDigestMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := record.New(candidate("1.0.0", "a"))

			require.ErrorIs(t, got.Stage(tt.offered), tt.wantErr)
			require.ErrorIs(t, got.Upgrade(tt.offered), tt.wantErr)
			assert.Nil(t, got.Staged)
			assert.Nil(t, got.Previous)
		})
	}
}

func TestRecord_UpgradeSwapsPointerAndKeepsPrevious(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))
	require.NoError(t, got.Enable())

	require.NoError(t, got.Upgrade(candidate("1.1.0", "b")))

	assert.Equal(t, record.Release{Version: "1.1.0", Digest: "b"}, got.Current)
	require.NotNil(t, got.Previous)
	assert.Equal(t, record.Release{Version: "1.0.0", Digest: "a"}, *got.Previous)
	assert.Equal(t, record.StateIdle, got.State)
}

func TestRecord_AcceptAppliesTheStagedUpdate(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))
	require.NoError(t, got.Stage(candidate("1.1.0", "b")))

	require.NoError(t, got.Accept())

	assert.Equal(t, record.Version("1.1.0"), got.Current.Version)
	assert.Nil(t, got.Staged)
	assert.Equal(t, record.StateOff, got.State)
	require.ErrorIs(t, got.Accept(), fault.ErrInvalid)
}

func TestRecord_RollbackAndMigrated(t *testing.T) {
	got := record.New(candidate("1.0.0", "a"))
	require.ErrorIs(t, got.Rollback(), fault.ErrInvalid)

	require.NoError(t, got.Upgrade(candidate("1.1.0", "b")))
	require.NoError(t, got.Rollback())
	assert.Equal(t, record.Version("1.0.0"), got.Current.Version)
	assert.Nil(t, got.Previous)

	require.NoError(t, got.Upgrade(candidate("1.1.0", "b")))
	got.Migrated(3)
	got.Settle()
	assert.Nil(t, got.Previous)
	assert.Equal(t, 3, got.StorageVersion)
	require.ErrorIs(t, got.Rollback(), fault.ErrInvalid)
}

func TestRecord_BeginUninstall(t *testing.T) {
	on := record.New(candidate("1.0.0", "a"))
	require.NoError(t, on.Enable())
	off := record.New(candidate("1.0.0", "a"))
	bundled := record.New(candidate("1.0.0", "a"))
	bundled.Bundled = true

	tests := []struct {
		name    string
		rec     record.Entry
		wantErr error
		want    record.Desired
	}{
		{"on", on, record.ErrStillOn, record.DesiredEnabled},
		{"off", off, nil, record.DesiredUninstalling},
		{"bundled", bundled, record.ErrBundled, record.DesiredDisabled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := tt.rec

			err := rec.BeginUninstall()

			assert.Equal(t, tt.want, rec.Desired)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestRecord_LiveWhenEnabledAndFit(t *testing.T) {
	held := record.New(candidate("1.0.0", "a"))
	assert.False(t, held.Live())

	require.NoError(t, held.Enable())
	assert.True(t, held.Live())

	held.State = record.StateNeedsNewerCrowbar
	assert.False(t, held.Live())
}

type leavingCase struct {
	name    string
	act     func(t *testing.T, rec *record.Entry)
	bundled bool
	was     bool
}

func TestRecord_ComingWithCrowbarAndLeaving(t *testing.T) {
	tests := []leavingCase{
		{name: "comes with it", act: stays, bundled: true},
		{name: "is dropped from it", act: leaves, was: true},
		{name: "comes again", act: leavesAndReturns, bundled: true},
		{name: "is dropped and updated by its owner", act: leavesAndIsUpdated},
		{name: "never came with it", act: neverCame},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt leavingCase) run(
	t *testing.T,
) {
	rec := record.New(candidate("1.0.0", "a"))
	require.NoError(t, rec.ComeWithCrowbar())

	tt.act(t, &rec)

	assert.Equal(t, tt.bundled, rec.Bundled)
	assert.Equal(t, tt.was, rec.WasBundled)
}

func stays(
	*testing.T,
	*record.Entry,
) {
}

func leaves(
	t *testing.T,
	rec *record.Entry,
) {
	t.Helper()
	require.NoError(t, rec.LeaveCrowbar())
}

func leavesAndReturns(
	t *testing.T,
	rec *record.Entry,
) {
	t.Helper()
	require.NoError(t, rec.LeaveCrowbar())
	require.NoError(t, rec.ComeWithCrowbar())
}

func leavesAndIsUpdated(
	t *testing.T,
	rec *record.Entry,
) {
	t.Helper()
	require.NoError(t, rec.LeaveCrowbar())
	require.NoError(t, rec.Upgrade(candidate("1.1.0", "b")))
}

func neverCame(
	t *testing.T,
	rec *record.Entry,
) {
	t.Helper()
	*rec = record.New(candidate("1.0.0", "a"))
	require.NoError(t, rec.LeaveCrowbar())
}
