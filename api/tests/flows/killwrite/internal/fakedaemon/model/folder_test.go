package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
)

func TestExtensionFolder_IsOwnedByTheExtensionAndKeyedBySpace(t *testing.T) {
	require.Equal(t, model.Folder{ID: "ext-space-1", Owner: "ext", OwnerKey: "space-1"}, model.ExtensionFolder("ext", "space-1"))
}
