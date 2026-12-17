package extension_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ extensionlife.CommandPackages = (*extension.Extension)(nil)

func TestInstall(t *testing.T) {
	tests := []struct {
		name string
		path func(t *testing.T) string
		run  func(t *testing.T, r *rig, path string)
	}{
		{"records the package as installed and off", packageOf, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			installed, err := r.ext.Install(context.Background(), path)

			require.NoError(t, err)
			require.Equal(t, demoID, installed.ID)
			require.Equal(t, demoVersion, installed.Current.Version.String())
			require.Equal(t, "off", string(installed.State))
		}},
		{"registers the package's grants for approval", packageOf, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			_, err := r.ext.Install(context.Background(), path)
			require.NoError(t, err)

			_, err = r.ext.Grants(context.Background(), demoID)

			require.NoError(t, err)
		}},
		{"installing the same package again is a no-op", packageOf, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			_, err := r.ext.Install(context.Background(), path)
			require.NoError(t, err)

			again, err := r.ext.Install(context.Background(), path)

			require.NoError(t, err)
			require.Equal(t, demoVersion, again.Current.Version.String())
		}},
		{"refuses a file that is not a package", func(t *testing.T) string {
			t.Helper()
			return t.TempDir()
		}, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			_, err := r.ext.Install(context.Background(), path)

			require.Error(t, err)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t), tt.path(t))
		})
	}
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		wantErr error
	}{
		{"refuses while the extension is on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, registry.ErrStillOn},
		{"removes an installed extension that is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			err := r.ext.Remove(context.Background(), demoID)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestBeginRemoval(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		wantErr error
	}{
		{"refuses while the extension is on", turnOnRig, registry.ErrStillOn},
		{"keeps an extension that is off recorded as uninstalling", installRig, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			err := r.ext.BeginRemoval(t.Context(), demoID)

			require.ErrorIs(t, err, tt.wantErr)
			requireRemovableUnless(t, r, tt.wantErr)
		})
	}
}

func turnOnRig(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
}

func installRig(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.install(t)
}

func requireRemovableUnless(
	t *testing.T,
	r *rig,
	refused error,
) {
	t.Helper()
	if refused != nil {
		return
	}
	require.NoError(t, r.ext.Remove(t.Context(), demoID))
}

func TestRemoveCleansUp(t *testing.T) {
	r := newRig(t)
	r.install(t)

	require.NoError(t, r.ext.Remove(t.Context(), demoID))

	require.NoDirExists(t, filepath.Join(r.home, string(demoID)))
	listed, err := r.ext.Grants(t.Context(), demoID)
	require.NoError(t, err)
	require.Empty(t, listed)
}
