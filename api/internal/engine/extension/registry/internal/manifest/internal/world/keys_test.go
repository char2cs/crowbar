package world_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

func TestGate_ComplexKeyNamesItsLine(t *testing.T) {
	err := world.Gate([]byte("manifest: 1\n? [a]\n: 1\n"))

	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, "a key at line 2 is a list or a mapping; keys must be plain text", bad.Reason)
}
