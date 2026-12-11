package extension_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func (r *rig) crashAfterPointerSwap(
	t *testing.T,
) {
	t.Helper()
	pointer := filepath.Join(r.home, string(demoID), ".current")
	require.NoError(t, os.WriteFile(pointer, []byte(nextVersion+"\n"+demoVersion+"\n"), 0o600))
}

func TestRecover_FinishesAnUpdateWhoseSwapWasWritten(t *testing.T) {
	tests := []struct {
		name     string
		edit     func(manifest string) string
		migrates int
		storage  int
	}{
		{"without a storage change", identity, 0, 1},
		{"with a storage change", grownStorage, 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)
			r.stageWidened(t, tt.edit)
			r.crashAfterPointerSwap(t)

			_, err := r.ext.Boot(context.Background())

			require.NoError(t, err)
			held := r.held(t)
			require.Equal(t, nextVersion, held.Current.Version.String())
			require.Nil(t, held.Staged)
			require.Equal(t, tt.storage, held.StorageVersion)
			require.Len(t, r.guest.called(migrateExit), tt.migrates)
		})
	}
}

func TestRecover_LeavesAStagedUpdateWhoseSwapWasNeverWritten(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)

	_, err := r.ext.Boot(context.Background())

	require.NoError(t, err)
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.NotNil(t, held.Staged)
}

func TestRecover_AFailedMigrateSwapsBack(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, grownStorage)
	r.crashAfterPointerSwap(t)
	r.guest.migrated.Failed = true
	r.guest.migrated.Err = "bad schema"

	_, err := r.ext.Boot(context.Background())

	require.ErrorContains(t, err, "bad schema")
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
}
