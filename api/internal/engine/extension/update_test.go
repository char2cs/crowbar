package extension_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	nextVersion = "2.0.0"
	migrateExit = "migrate"
)

func grownStorage(
	manifest string,
) string {
	return strings.Replace(manifest, "storage-version: 1", "storage-version: 2", 1)
}

func widened(
	manifest string,
) string {
	return strings.Replace(manifest, "net: [example.org]", "net: [example.org, other.org]", 1)
}

func renamed(
	manifest string,
) string {
	return strings.Replace(manifest, "name: Demo\n", "name: Demo Two\n", 1)
}

func (r *rig) installAt(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) (
	*registry.Record,
	error,
) {
	t.Helper()
	return r.ext.Install(context.Background(), packageAt(t, version, edit))
}

func (r *rig) held(
	t *testing.T,
) *registry.Record {
	t.Helper()
	held, err := r.reg.Find(context.Background(), demoID)
	require.NoError(t, err)
	return held
}

func TestUpdate_AppliesWhenGrantsAreNotWidened(t *testing.T) {
	tests := []struct {
		name     string
		edit     func(manifest string) string
		storage  int
		migrates int
	}{
		{"same storage version", identity, 1, 0},
		{"grown storage version migrates", grownStorage, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)

			updated, err := r.installAt(t, nextVersion, tt.edit)

			require.NoError(t, err)
			require.Equal(t, nextVersion, updated.Current.Version.String())
			require.Nil(t, updated.Staged)
			require.Equal(t, tt.storage, updated.StorageVersion)
			require.Len(t, r.guest.called(migrateExit), tt.migrates)
			require.FileExists(t, filepath.Join(r.home, string(demoID), nextVersion, demoWasmName))
			require.NoDirExists(t, filepath.Join(r.home, string(demoID), demoVersion))
		})
	}
}

func TestUpdate_WidenedGrantsWaitInReview(t *testing.T) {
	r := newRig(t)
	r.install(t)

	staged, err := r.installAt(t, nextVersion, widened)

	require.NoError(t, err)
	require.Equal(t, demoVersion, staged.Current.Version.String())
	require.NotNil(t, staged.Staged)
	require.Equal(t, nextVersion, staged.Staged.Version.String())
	require.Empty(t, r.guest.called(migrateExit))
}

func TestUpdate_Refusals(t *testing.T) {
	tests := []struct {
		name    string
		version string
		edit    func(manifest string) string
	}{
		{"lower version", "0.9.0", identity},
		{"same version with another package", demoVersion, renamed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)

			_, err := r.installAt(t, tt.version, tt.edit)

			require.Error(t, err)
			held := r.held(t)
			require.Equal(t, demoVersion, held.Current.Version.String())
			require.Nil(t, held.Staged)
		})
	}
}

func TestUpdate_ReinstallingTheSamePackageKeepsApprovals(t *testing.T) {
	r := newRig(t)
	path := packageOf(t)
	_, err := r.ext.Install(context.Background(), path)
	require.NoError(t, err)
	require.NoError(t, r.ext.Approve(context.Background(), firstGrant(t, r), decision()))
	before, err := r.ext.Grants(context.Background(), demoID)
	require.NoError(t, err)

	_, err = r.ext.Install(context.Background(), path)

	require.NoError(t, err)
	after, err := r.ext.Grants(context.Background(), demoID)
	require.NoError(t, err)
	require.Equal(t, before, after)
}
