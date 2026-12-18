package split

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPresentSources(t *testing.T) {
	h := testutil.FixtureHome(t)
	none, err := presentSources(h)
	require.NoError(t, err)
	assert.Empty(t, none)

	testutil.WriteFile(t, h, "state/view.db", "x")

	some, err := presentSources(h)

	require.NoError(t, err)
	assert.Equal(t, []string{"state/view.db"}, some)
}

func TestRemoveSource_RemovesTheFileAndItsJournal(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "x")
	testutil.WriteFile(t, h, "state/view.db-wal", "x")

	require.NoError(t, removeSource(h, "state/view.db"))

	assert.NoFileExists(t, place.Source(h, "state/view.db"))
	assert.NoFileExists(t, place.Source(h, "state/view.db-wal"))
	require.NoError(t, removeSource(h, "state/view.db"))
}
