package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModals(t *testing.T) {
	got, _ := read(t)

	modals := got.Entry.Contributions.Modals
	require.Len(t, modals, 2)
	assert.Equal(t, "discard", modals[0].ID)
	assert.Equal(t, "Discard worktree", modals[0].Title)
	assert.Equal(t, "ui/index.html#discard", modals[0].Entry)
	assert.Equal(t, "small", modals[0].Size)
	assert.Equal(t, []string{"folder"}, modals[0].Params)
}
