package dispatch

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/check"

	"github.com/stretchr/testify/require"
)

func TestImportsCoversEveryImport(t *testing.T) {
	require.NoError(t, check.Provided(Imports()))
}
