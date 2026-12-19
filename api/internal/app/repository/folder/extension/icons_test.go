package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/extension"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/fixture"
	extensionfolder "github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
)

var _ extensionfolder.IconStore = (*extension.Icons)(nil)

func TestExtensionIcons_PutIcon(t *testing.T) {
	icons := extension.NewIcons(fixture.Open(t))

	ref, err := icons.PutIcon(context.Background(), []byte("png bytes"))

	require.NoError(t, err)
	assert.Contains(t, ref, "image:")
}

func TestExtensionIcons_PutIconRefusesNoBytes(t *testing.T) {
	icons := extension.NewIcons(fixture.Open(t))

	ref, err := icons.PutIcon(context.Background(), nil)

	require.Error(t, err)
	assert.Empty(t, ref)
}
