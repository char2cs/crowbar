package destination

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func TestSpaceSession_RecordsSpacesAndFoldersThroughTheRecorder(t *testing.T) {
	r := NewRecorder()
	session := SpaceSession{r}

	require.NoError(t, session.PutSpace(context.Background(), space.Space{ID: "s1"}))
	require.NoError(t, session.PutFolder(context.Background(), folder.Folder{ID: "f1"}))

	assert.Equal(t, 1, r.Puts["space:s1"])
	assert.Equal(t, 1, r.Puts["user-folder:f1"])
}
