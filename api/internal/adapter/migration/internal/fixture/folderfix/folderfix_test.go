package folderfix_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestNewRecordedFolders_StartsEmpty(t *testing.T) {
	written := folderfix.NewRecordedFolders()

	assert.Empty(t, written.Folders)
	assert.Empty(t, written.Threads)
}

func TestNewFoldersCorpus_HasChatsAndHome(t *testing.T) {
	corpus := folderfix.NewFoldersCorpus(t, testutil.FixtureHome(t))

	require.NotEmpty(t, corpus.Home.Projects)
	assert.NotNil(t, corpus.Chats)
}
