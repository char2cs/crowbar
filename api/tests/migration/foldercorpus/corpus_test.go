package foldercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
)

func TestNewFoldersCorpus_WritesTheCheckoutsItNames(t *testing.T) {
	corpus := foldercorpus.NewFoldersCorpus(t, testutil.FixtureHome(t))

	assert.DirExists(t, corpus.Live)
	assert.NoDirExists(t, corpus.Missing)
	require.NotEmpty(t, corpus.Chats.Records)
}
