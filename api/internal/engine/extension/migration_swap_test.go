package extension_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

func TestUpdate_FailedMigrateSwapsBack(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.migrated = witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}

	_, err := r.installAt(t, nextVersion, grownStorage)

	require.ErrorContains(t, err, "bad schema")
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.Equal(t, 1, held.StorageVersion)
	require.NoDirExists(t, filepath.Join(r.home, string(demoID), nextVersion))
	require.NoError(t, r.callTimes(t, 1))
}

func TestAccept_FailedMigrateSwapsBack(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, grownStorage)
	r.guest.migrated = witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}

	err := r.ext.Accept(context.Background(), demoID, decision())

	require.ErrorContains(t, err, "bad schema")
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.NoDirExists(t, filepath.Join(r.home, string(demoID), nextVersion))
}
