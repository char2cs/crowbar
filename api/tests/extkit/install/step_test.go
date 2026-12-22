package install_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestSteps(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	subject := manifest.Subject{ID: "sample", Package: "sample-1.0.0.crowbar-ext", Update: "sample-2.0.0.crowbar-ext", Migrate: crowbar.BadPackage}
	tests := []struct {
		name    string
		step    func(context.Context, *session.Session, manifest.Subject) error
		wantErr bool
	}{
		{name: "ensured", step: install.Ensured},
		{name: "removed", step: install.Removed},
		{name: "installed", step: install.Installed},
		{name: "disabled", step: install.Disabled},
		{name: "uninstalled", step: install.Uninstalled},
		{name: "updated installs the update package", step: install.Updated},
		{name: "migrated installs the migrate package", step: install.Migrated, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.step(ctx, sess, subject)
			require.Equal(t, tt.wantErr, err != nil, err)
		})
	}
}

func TestRequireReinstallable(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr error
	}{
		{name: "a subject of its own", id: "sample"},
		{name: "the bundled subject", id: install.BundledID, wantErr: install.ErrNotApplicable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, install.RequireReinstallable(manifest.Subject{ID: tt.id}), tt.wantErr)
		})
	}
}
