package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func TestSettings(t *testing.T) {
	got, _ := read(t)

	settings := got.Entry.Contributions.Settings
	require.Len(t, settings, 2)
	assert.Equal(t, contribution.Setting{
		Key:         "git.showGitStatusInFileTree",
		Section:     "File Tree",
		Title:       "Show Git Status In File Tree",
		Description: "Display Git color decorations in Files",
		Type:        "boolean",
		Default:     true,
		Scope:       "global",
	}, settings[1])
}
