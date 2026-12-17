package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommands(t *testing.T) {
	got, _ := read(t)

	commands := got.Entry.Contributions.Commands
	require.Len(t, commands, 2)
	assert.Equal(t, "git.showChanges", commands[1].ID)
	assert.Equal(t, "Show changes", commands[1].Title)
	assert.Equal(t, "space", commands[1].When)
	assert.Equal(t, "mod+3", commands[1].Keybinding)
}
