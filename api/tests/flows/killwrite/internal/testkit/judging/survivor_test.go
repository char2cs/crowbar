package judging_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit/judging"
)

func TestSurvivor(t *testing.T) {
	scenario, folders, placed, recorded := judging.Survivor()

	require.Equal(t, "t", scenario.Thread)
	require.Equal(t, "f", folders[0].ID)
	require.Equal(t, "f", placed[0].Folder)
	require.Equal(t, "t", recorded[0].ID)
}
