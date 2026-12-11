package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

var errBoot = errors.New("boom")

type bootWorld struct {
	leases     *fakeLeaseLog
	recovery   *fakeMoveRecovery
	placements *fakePlaceWorld
	operations *bootOpFake
	late       []string
	earlier    []bootEarlier
}

type bootEarlier struct {
	leases     int
	recoveries int
	operations int
}

func (w *bootWorld) record(
	name string,
) {
	w.late = append(w.late, name)
	w.earlier = append(w.earlier, bootEarlier{
		leases:     len(w.leases.steps),
		recoveries: w.recovery.runs,
		operations: len(w.operations.steps),
	})
}

func newBootWorld() *bootWorld {
	return &bootWorld{
		leases:   &fakeLeaseLog{},
		recovery: &fakeMoveRecovery{},
		placements: &fakePlaceWorld{
			rows: map[domain.ThreadID]domainfolder.Placement{},
		},
		operations: &bootOpFake{},
	}
}

func (w *bootWorld) boot(
	extensionsErr error,
	relayErr error,
) *reconcile.Boot {
	extensions := func(context.Context) error {
		w.record("extensions")
		return extensionsErr
	}
	relay := func(context.Context) error {
		w.record("relay")
		return relayErr
	}
	return reconcile.NewBoot(
		reconcile.NewBootLeases(w.leases, w.leases),
		reconcile.NewBootMoves(w.recovery, fakeSpaces{}, fakeMoveFolders{}, &fakeMoveThreads{}),
		newPlacements(w.placements),
		w.operations.boot(),
		extensions,
		relay,
	)
}

func TestBootRun(t *testing.T) {
	tests := []struct {
		name          string
		prepare       func(w *bootWorld)
		extensionsErr error
		relayErr      error
		wantErr       string
	}{
		{name: "every step runs and the pass returns clean"},
		{
			name:    "a failing lease step does not skip later repairs",
			prepare: func(w *bootWorld) { w.leases.lapseErr = errBoot },
			wantErr: "reconcile: boot: leases: reconcile: leases: lapse held leases: boom",
		},
		{
			name:    "failing operations still reconcile extensions and drain",
			prepare: func(w *bootWorld) { w.operations.recoverErr = errBoot },
			wantErr: "reconcile: boot: operations: boom",
		},
		{
			name:          "failing extensions still drain the outbox",
			extensionsErr: errBoot,
			wantErr:       "reconcile: boot: extensions: boom",
		},
		{
			name:     "a failing relay is reported",
			relayErr: errBoot,
			wantErr:  "reconcile: boot: relay: boom",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertBootRun(t, tc.prepare, tc.extensionsErr, tc.relayErr, tc.wantErr)
		})
	}
}

func assertBootRun(
	t *testing.T,
	prepare func(w *bootWorld),
	extensionsErr error,
	relayErr error,
	wantErr string,
) {
	t.Helper()
	world := newBootWorld()
	if prepare != nil {
		prepare(world)
	}

	err := world.boot(extensionsErr, relayErr).Run(t.Context())

	assert.Equal(t, []string{"sweep", "lapse"}, world.leases.steps)
	assert.Equal(t, 1, world.recovery.runs)
	assert.Equal(t, []string{"recover"}, world.operations.steps)
	assert.Equal(t, []string{"extensions", "relay"}, world.late)
	ranFirst := bootEarlier{leases: 2, recoveries: 1, operations: 1}
	assert.Equal(t, []bootEarlier{ranFirst, ranFirst}, world.earlier)
	if wantErr == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, errBoot)
	assert.Contains(t, err.Error(), wantErr)
}

func TestBootRunIsRepeatable(t *testing.T) {
	world := newBootWorld()
	boot := world.boot(nil, nil)

	require.NoError(t, boot.Run(t.Context()))
	require.NoError(t, boot.Run(t.Context()))

	assert.Empty(t, world.placements.rows)
	assert.Zero(t, world.placements.writes)
	assert.Equal(t, []string{"extensions", "relay", "extensions", "relay"}, world.late)
}
