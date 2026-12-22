package foldercorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
)

func TestRecordedFolders_RefusesAMintOnce(t *testing.T) {
	recorded := foldercorpus.NewRecordedFolders()
	recorded.FailMint = true

	require.Error(t, recorded.MintThread(t.Context(), intake.Minted{ID: "t"}))
	require.NoError(t, recorded.MintThread(t.Context(), intake.Minted{ID: "t"}))

	assert.Equal(t, []string{"thread:t"}, recorded.Puts)
}
