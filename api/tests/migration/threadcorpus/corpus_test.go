package threadcorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/tests/migration/threadcorpus"
)

func TestNewThreadsCorpus_HoldsChatsToImport(t *testing.T) {
	corpus := threadcorpus.NewThreadsCorpus(t, testutil.FixtureHome(t))

	require.NotEmpty(t, corpus.Chats.Records)
	assert.NotEmpty(t, corpus.Home.Projects)
}
