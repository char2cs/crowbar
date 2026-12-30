package rowwork_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/rowwork"
)

func TestNobody_HasNoWorkAnywhereAndNeverChanges(
	t *testing.T,
) {
	source := rowwork.Nobody()

	working, err := source.WorkingFolders(t.Context(), "space")

	require.NoError(t, err)
	assert.Empty(t, working)
	select {
	case changed := <-source.Changed():
		t.Fatalf("nobody announced %v", changed)
	default:
	}
}
