package spacecorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
)

func TestSnapshotSource_ClassifiesItsHome(t *testing.T) {
	source := spacecorpus.SnapshotSource{Home: spacecorpus.SpacesHome()}

	got, err := source.Snapshot(t.Context(), home.Home{})

	require.NoError(t, err)
	assert.Equal(t, source.Home, got.Home)
	assert.NotEmpty(t, got.Rows)
}
