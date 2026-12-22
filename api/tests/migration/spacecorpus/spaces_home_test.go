package spacecorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
)

func TestSpacesHome_HoldsTwoProjects(t *testing.T) {
	got := spacecorpus.SpacesHome()

	require.Len(t, got.Projects, 2)
	assert.Equal(t, "p1", got.Projects[0].ID)
}
