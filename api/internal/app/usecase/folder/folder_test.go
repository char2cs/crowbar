package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/folder"
)

func TestNew_EveryRoleReachesItsPort(t *testing.T) {
	w := newWorld(nil, nil)
	roles := w.usecase()

	_, readErr := roles.Reader.Tree(context.Background(), spaceID)
	_, createErr := roles.Writer.Create(context.Background(), usecase.CreateInput{Space: spaceID, ID: "n", Label: "a"})
	moveErr := roles.Arranger.Move(context.Background(), usecase.MoveInput{Space: spaceID, ID: "n"})

	require.NoError(t, readErr)
	require.NoError(t, createErr)
	require.NoError(t, moveErr)
	assert.Len(t, w.creates.requests, 1)
	assert.Equal(t, []structure.MoveFolderRequest{{Space: spaceID, ID: "n"}}, w.moves.requests)
}
