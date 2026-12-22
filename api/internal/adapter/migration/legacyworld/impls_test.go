package legacyworld

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestWorld_ImplsOverridesEveryImportStep(t *testing.T) {
	impls := World{}.Impls(Sessions{})

	for _, number := range []int{catalog.Spaces, catalog.Folders, catalog.Threads, catalog.SplitViewDB, catalog.ThreadData, catalog.HandOff, catalog.Drop} {
		assert.NotNil(t, impls[number].Apply, number)
	}
}

func TestOpener_OpenHandsBackItsSession(t *testing.T) {
	session, err := opener[string]{session: "the session"}.Open(context.Background(), testutil.FixtureHome(t))

	require.NoError(t, err)
	assert.Equal(t, "the session", session)
}
