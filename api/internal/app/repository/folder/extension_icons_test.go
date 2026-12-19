package folder_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var _ extensionfolder.IconStore = (*folder.ExtensionIcons)(nil)

func TestExtensionIcons_PutIcon(t *testing.T) {
	icons := folder.NewExtensionIcons(open(t))

	ref, err := icons.PutIcon(context.Background(), []byte("png bytes"))

	require.NoError(t, err)
	assert.Contains(t, ref, "image:")
}

func TestExtensionIcons_PutIconRefusesNoBytes(t *testing.T) {
	icons := folder.NewExtensionIcons(open(t))

	ref, err := icons.PutIcon(context.Background(), nil)

	require.Error(t, err)
	assert.Empty(t, ref)
}
