package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertedListsKeepManifestOrder(t *testing.T) {
	got, _ := read(t)

	actions := got.Entry.Contributions.Actions
	require.Len(t, actions, 9)
	assert.Equal(t, "git.detach", actions[0].ID)
	assert.Equal(t, "git.add-repo", actions[8].ID)
}

func TestEmptyListsStayNil(t *testing.T) {
	got, _ := read(t)

	assert.Nil(t, got.Entry.Contributions.Views)
	assert.Nil(t, got.Entry.Contributions.AttachmentTypes)
	assert.Nil(t, got.Provides)
	assert.Nil(t, got.Uses)
}
