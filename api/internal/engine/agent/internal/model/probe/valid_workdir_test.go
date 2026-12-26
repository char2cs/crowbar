package probe_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidWorkdir(t *testing.T) {
	dir := t.TempDir()

	clean, err := probe.ValidWorkdir(dir + "/.")

	require.NoError(t, err)
	assert.Equal(t, dir, clean)
}

func TestValidWorkdir_RefusesWhatIsNotAnExistingAbsoluteDirectory(t *testing.T) {
	for _, dir := range []string{"", "relative", "/nonexistent-worktree"} {
		_, err := probe.ValidWorkdir(dir)

		assert.ErrorIs(t, err, probe.ErrInvalidWorkdir, dir)
	}
}
