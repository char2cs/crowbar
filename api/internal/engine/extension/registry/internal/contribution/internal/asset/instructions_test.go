package asset_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/asset"
)

func TestInstructions(t *testing.T) {
	require.NoError(t, asset.Instructions(make([]byte, 8<<10)))
	require.ErrorContains(t, asset.Instructions(make([]byte, 8<<10+1)), "8192")
}
