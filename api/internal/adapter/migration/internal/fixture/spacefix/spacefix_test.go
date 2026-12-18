package spacefix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/spacefix"
)

func TestSpacesHome_HasProjectsAndWorkspaces(t *testing.T) {
	home := spacefix.SpacesHome()

	assert.NotEmpty(t, home.Projects)
	assert.NotEmpty(t, home.Workspaces)
}

func TestNewRecordedSpaces_StartsEmpty(t *testing.T) {
	written := spacefix.NewRecordedSpaces()

	assert.Empty(t, written.Spaces)
	assert.Empty(t, written.Folders)
}
