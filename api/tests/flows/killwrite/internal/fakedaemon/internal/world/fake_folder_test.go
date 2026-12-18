package world

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtensionFolder_IsOwnedByTheExtensionAndKeyedBySpace(t *testing.T) {
	require.Equal(t, FakeFolder{ID: "ext-space-1", Owner: "ext", OwnerKey: "space-1"}, ExtensionFolder("ext", "space-1"))
}
