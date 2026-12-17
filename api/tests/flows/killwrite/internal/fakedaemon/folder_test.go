package fakedaemon

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtensionFolder_IsOwnedByTheExtensionAndKeyedBySpace(t *testing.T) {
	require.Equal(t, fakeFolder{ID: "ext-space-1", Owner: "ext", OwnerKey: "space-1"}, extensionFolder("ext", "space-1"))
}
