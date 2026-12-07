package wacogo

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDispatchImportsCoversEveryImport(t *testing.T) {
	require.NoError(t, requireImports(dispatchImports()))
}
