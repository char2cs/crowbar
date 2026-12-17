package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestUninstallRemovesTheRecordAfterTheCleanup(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.settings.values = []domainsetting.Value{{Key: "flow.a"}}

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	assert.Equal(t, []string{
		"begin flow",
		"detach s1 flow",
		"sweep s1 flow",
		"detach s2 flow",
		"sweep s2 flow",
		"setting flow.a",
		"storage flow",
		"secrets flow",
		"remove flow",
	}, setup.journal.steps)
}

func TestUninstallRefusedTouchesNothingElse(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.packages.fail = errBoom

	err := setup.life().Uninstall(context.Background(), extensionID)

	require.ErrorIs(t, err, errBoom)
	assert.Equal(t, []string{"begin flow"}, setup.journal.steps)
}

func TestUninstallKeepsGoingAfterEachFailure(t *testing.T) {
	t.Parallel()
	full := []string{
		"begin flow",
		"detach s1 flow",
		"sweep s1 flow",
		"detach s2 flow",
		"sweep s2 flow",
		"storage flow",
		"secrets flow",
	}
	tests := []struct {
		name string
		fail func(r *rig)
		want []string
	}{
		{"spaces", func(r *rig) { r.spaces.fail = errBoom }, []string{"begin flow", "storage flow", "secrets flow"}},
		{"detach", func(r *rig) { r.folders.detach = errBoom }, []string{"begin flow", "detach s1 flow", "detach s2 flow", "storage flow", "secrets flow"}},
		{"sweep", func(r *rig) { r.folders.sweep = errBoom }, full},
		{"settings list", func(r *rig) { r.settings.list = errBoom }, full},
		{"storage", func(r *rig) { r.storage.fail = errBoom }, full},
		{"secrets", func(r *rig) { r.secrets.fail = errBoom }, full},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			setup := newRig()
			tt.fail(setup)

			err := setup.life().Uninstall(context.Background(), extensionID)

			require.ErrorIs(t, err, errBoom)
			assert.Equal(t, tt.want, setup.journal.steps)
		})
	}
}
