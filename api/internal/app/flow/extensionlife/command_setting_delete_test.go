package extensionlife_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestUninstallDeletesEachOwnedSettingKeyOnce(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.settings.values = []domainsetting.Value{
		{Key: "flow.b"},
		{Key: "flow.a"},
		{Key: "flow.a", Space: "s1"},
		{Key: "other.x"},
	}

	require.NoError(t, setup.life().Uninstall(context.Background(), extensionID))

	var deleted []string
	for _, step := range setup.journal.steps {
		if len(step) > 8 && step[:8] == "setting " {
			deleted = append(deleted, step)
		}
	}
	assert.Equal(t, []string{"setting flow.a", "setting flow.b"}, deleted)
}

func TestUninstallReportsSettingDeleteFailure(t *testing.T) {
	t.Parallel()
	setup := newRig()
	setup.settings.values = []domainsetting.Value{{Key: "flow.a"}}
	setup.settings.remove = errBoom

	err := setup.life().Uninstall(context.Background(), extensionID)

	require.ErrorIs(t, err, errBoom)
	assert.Contains(t, setup.journal.steps, "secrets flow")
}
