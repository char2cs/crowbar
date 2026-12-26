package spacecorpus_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
)

func TestRecordedSpaces_RefusesAFolderOnce(t *testing.T) {
	recorded := spacecorpus.NewRecordedSpaces()
	recorded.FailOnce, recorded.FailAt = true, "f"

	require.NoError(t, recorded.PutSpace(t.Context(), space.Space{ID: "p"}))
	require.Error(t, recorded.PutFolder(t.Context(), folder.Folder{ID: "f"}))
	require.NoError(t, recorded.PutFolder(t.Context(), folder.Folder{ID: "f"}))

	assert.Equal(t, []string{"space:p", "folder:f"}, recorded.Puts)
}
