package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdate_MigratesFromTheStoredVersion(t *testing.T) {
	r := newRig(t)
	r.install(t)

	_, err := r.installAt(t, nextVersion, grownStorage)

	require.NoError(t, err)
	calls := r.guest.called(migrateExit)
	require.Len(t, calls, 1)
	require.Equal(t, []any{uint32(1)}, calls[0].args)
}

func TestAccept_MigratesWhenStorageGrew(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, grownStorage)

	require.NoError(t, r.ext.Accept(context.Background(), demoID, decision()))

	require.Len(t, r.guest.called(migrateExit), 1)
	require.Equal(t, 2, r.held(t).StorageVersion)
}
